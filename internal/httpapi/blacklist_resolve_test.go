package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-kit/auth"

	"tellurion-risk/internal/rule"
)

// 本文件是「按内容哈希读取名单」端点（core 服务间只读面）的传输层判据：
//   - 200：hash 与名单内容一致，返回条目 + `resolved_at`；
//   - 404：hash 与当前内容不符（内容寻址下找不到这份内容），绝不返回空名单冒充；
//   - 400：list_id 缺失 / hash 不是 64 位小写 hex / 未知字段；
//   - 403：非 service 角色（viewer / trader / admin）一律拒；
//   - 503：无 JWT secret 的第 2 态（写口径 fail-closed）；
//   - 空名单：命中空内容 hash ⇒ 200 + `[]`（空集是合法内容，不是 404）。

const resolvePath = "/api/risk/blacklist/resolve"

type resolveHarness struct {
	srv         *Server
	svc         *rule.BlacklistService
	serviceTok  string
	viewerTok   string
	noSecretSrv *Server
}

func newResolveHarness(t *testing.T) *resolveHarness {
	t.Helper()
	newServer := func(az Authorizer) (*Server, *rule.BlacklistService) {
		rules, err := rule.New(rule.Options{Store: rule.NewMemory(), Now: blacklistHTTPNow})
		if err != nil {
			t.Fatalf("rule.New: %v", err)
		}
		bsvc, err := rule.NewBlacklistService(rule.BlacklistOptions{
			Store: rule.NewMemoryBlacklistStore(),
			Now:   blacklistHTTPNow,
		})
		if err != nil {
			t.Fatalf("rule.NewBlacklistService: %v", err)
		}
		return New(rules, WithBlacklist(bsvc), WithAuthorizer(az)), bsvc
	}

	ts := auth.NewTokenService(auth.Config{JWTSecret: []byte("risk-blacklist-resolve-test")})
	srv, bsvc := newServer(NewAuthorizer(ts))
	noSecret, _ := newServer(NewAuthorizer(auth.NewTokenService(auth.Config{})))
	return &resolveHarness{
		srv:         srv,
		svc:         bsvc,
		serviceTok:  issueToken(t, ts, "service:core", serviceRole),
		viewerTok:   issueToken(t, ts, "alice", "viewer"),
		noSecretSrv: noSecret,
	}
}

func (h *resolveHarness) do(t *testing.T, srv *Server, token, body string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, resolvePath, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec.Result(), rec.Body.String()
}

// seed 落一组在册条目并返回该名单的内容哈希。
func (h *resolveHarness) seed(t *testing.T, listID string, symbols ...string) string {
	t.Helper()
	now := blacklistHTTPNow()
	for _, symbol := range symbols {
		if _, err := h.svc.UpsertEntry(context.Background(), listID, rule.BlacklistEntry{
			Symbol:        symbol,
			Reason:        "立案调查",
			Source:        "sse.announcement",
			AnnounceTime:  now.Add(-48 * time.Hour),
			EffectiveFrom: now.Add(-24 * time.Hour),
			ExpiresAt:     now.Add(30 * 24 * time.Hour),
			Severity:      "veto",
			Status:        rule.BlacklistStatusActive,
		}); err != nil {
			t.Fatalf("seed %s: %v", symbol, err)
		}
	}
	hash, err := h.svc.ListVersion(context.Background(), listID)
	if err != nil {
		t.Fatalf("ListVersion(%s): %v", listID, err)
	}
	return hash
}

type blacklistResolveWire struct {
	ListID          string                `json:"list_id"`
	ListVersionHash string                `json:"list_version_hash"`
	EntryCount      int                   `json:"entry_count"`
	Entries         []rule.BlacklistEntry `json:"entries"`
	ResolvedAt      string                `json:"resolved_at"`
	Error           string                `json:"error"`
	Code            string                `json:"code"`
}

func TestBlacklistResolve_ServiceRoleReadsContentAddressedList(t *testing.T) {
	h := newResolveHarness(t)
	hash := h.seed(t, "gov", "600000.SH", "000001.SZ")

	resp, body := h.do(t, h.srv, h.serviceTok,
		`{"list_id":"gov","list_version_hash":"`+hash+`"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve: %d %s", resp.StatusCode, body)
	}
	got := decode[blacklistResolveWire](t, body)
	if got.ListID != "gov" || got.ListVersionHash != hash || got.EntryCount != 2 || len(got.Entries) != 2 {
		t.Fatalf("resolve body: %s", body)
	}
	// 内容按 symbol 升序（与 ListBlacklistEntries 同口径），不是 map 序。
	if got.Entries[0].Symbol != "000001.SZ" || got.Entries[1].Symbol != "600000.SH" {
		t.Fatalf("entries must be symbol-ascending: %s", body)
	}
	if got.Entries[0].Reason == "" || got.Entries[0].AnnounceTime.IsZero() {
		// 条目必须带全内容（理由 / 公告时间是 PIT 判定的锚点），不能是空壳。
		t.Fatalf("entries must carry full content: %s", body)
	}
	if got.ResolvedAt != blacklistHTTPNow().Format("2006-01-02T15:04:05Z07:00") {
		t.Fatalf("resolved_at = %q, want the service clock", got.ResolvedAt)
	}
}

func TestBlacklistResolve_EmptyListIsValidContent(t *testing.T) {
	h := newResolveHarness(t)
	emptyHash, err := rule.BlacklistListHash(rule.BlacklistList{ListID: "gov"})
	if err != nil {
		t.Fatalf("empty hash: %v", err)
	}
	resp, body := h.do(t, h.srv, h.serviceTok,
		`{"list_id":"gov","list_version_hash":"`+emptyHash+`"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("empty list resolve: %d %s", resp.StatusCode, body)
	}
	if got := decode[blacklistResolveWire](t, body); got.EntryCount != 0 || got.Entries == nil {
		t.Fatalf("empty list must encode entries as [] and count 0: %s", body)
	}
	if !strings.Contains(body, `"entries":[]`) {
		t.Fatalf("empty entries must be [] not null: %s", body)
	}
}

func TestBlacklistResolve_HashMismatchIs404(t *testing.T) {
	h := newResolveHarness(t)
	_ = h.seed(t, "gov", "600000.SH")

	// 未知 hash（64 位 hex 但不对）。
	resp, body := h.do(t, h.srv, h.serviceTok,
		`{"list_id":"gov","list_version_hash":"`+strings.Repeat("0", 64)+`"}`)
	wantCode(t, resp.StatusCode, body, http.StatusNotFound, "blacklist_list_not_found")
	if strings.Contains(body, "entries") {
		t.Fatalf("404 must not carry list content: %s", body)
	}

	// 同内容不同 list_id：hash 合法但对着另一份名单 ⇒ 也不许返回（hash 与 list 不匹配）。
	otherHash := h.seed(t, "other", "600519.SH")
	resp, body = h.do(t, h.srv, h.serviceTok,
		`{"list_id":"gov","list_version_hash":"`+otherHash+`"}`)
	wantCode(t, resp.StatusCode, body, http.StatusNotFound, "blacklist_list_not_found")
}

func TestBlacklistResolve_InvalidParams(t *testing.T) {
	h := newResolveHarness(t)
	hash := h.seed(t, "gov", "600000.SH")

	cases := []struct{ name, body string }{
		{"missing list_id", `{"list_version_hash":"` + hash + `"}`},
		{"blank list_id", `{"list_id":"  ","list_version_hash":"` + hash + `"}`},
		{"missing hash", `{"list_id":"gov"}`},
		{"short hash", `{"list_id":"gov","list_version_hash":"` + hash[:63] + `"}`},
		{"uppercase hash", `{"list_id":"gov","list_version_hash":"` + strings.ToUpper(hash) + `"}`},
		{"unknown field", `{"list_id":"gov","list_version_hash":"` + hash + `","oops":1}`},
		{"not object", `[1]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := h.do(t, h.srv, h.serviceTok, tc.body)
			wantCode(t, resp.StatusCode, body, http.StatusBadRequest, "invalid_params")
		})
	}
}

func TestBlacklistResolve_NonServiceRolesForbidden(t *testing.T) {
	h := newResolveHarness(t)
	hash := h.seed(t, "gov", "600000.SH")
	body := `{"list_id":"gov","list_version_hash":"` + hash + `"}`

	// 名单内容带公告时间与有效期（PIT 敏感）：人角色一律不是这端点的调用方。
	resp, body2 := h.do(t, h.srv, h.viewerTok, body)
	wantCode(t, resp.StatusCode, body2, http.StatusForbidden, "forbidden")

	// 无凭证 ⇒ 401（不是 403：没带凭证与带了但不够是两件事）。
	resp, body2 = h.do(t, h.srv, "", body)
	wantCode(t, resp.StatusCode, body2, http.StatusUnauthorized, "unauthenticated")
}

func TestBlacklistResolve_NoSecretFailsClosed(t *testing.T) {
	h := newResolveHarness(t)
	resp, body := h.do(t, h.noSecretSrv, "",
		`{"list_id":"gov","list_version_hash":"`+strings.Repeat("0", 64)+`"}`)
	wantCode(t, resp.StatusCode, body, http.StatusServiceUnavailable, "auth_unavailable")
}
