package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"tellurion-risk/internal/rule"
)

// 本文件是 V-31 复核面（I-V31.P6 / E-V31-4）的传输层：
//
//	POST /api/risk/blacklist/resolve                        按内容哈希读取名单（service 专用）
//	POST /api/risk/blacklist/{symbol}/appeals                    提交申诉（理由必填）
//	POST /api/risk/blacklist/{symbol}/appeals/{seq}/approve      审批申诉（四眼：审批人 ≠ 申诉人）
//	POST /api/risk/blacklist/{symbol}/removals                   移除（理由必填 + 已批准申诉）
//	GET  /api/risk/blacklist/{symbol}/reviews                    复核历史（append-only）
//
// 身份一律取自鉴权 claims（actorOf），不由请求体自报；「无审批移除」由领域层拒（409），
// 这里不做二次放行。

type appealBody struct {
	Reason string `json:"reason"`
}

type removalBody struct {
	Reason      string `json:"reason"`
	ApprovalSeq int64  `json:"approval_seq"`
}

type reviewsBody struct {
	Symbol  string                     `json:"symbol"`
	Reviews []rule.BlacklistReviewView `json:"reviews"`
	Count   int                        `json:"count"`
}

// resolveBlacklistRequest 是内容寻址读取的入参：名单标识 + 声称的名单版本哈希。
// 两者都必须给：hash 不含 list_id（同内容不同名单同 hash），只凭 hash 无法判定
// 「哪份名单的内容」，也就无法拒掉「hash 与名单不匹配」。
type resolveBlacklistRequest struct {
	ListID          string `json:"list_id"`
	ListVersionHash string `json:"list_version_hash"`
}

// resolveBlacklistBody 是名单内容的线上形状。entries 与 contracts/risk.BlacklistList
// 的条目形状逐字段同源（`rule.BlacklistEntry` 就是 contracts 的别名，ADR-040 D2），
// 因此 core 拿到后可直接按 `BlacklistList.Hash()` 重新派生校验，无需第二套映射。
// `resolved_at` 是本次解析的服务端时刻，供调用方落 `as_of`。
type resolveBlacklistBody struct {
	ListID          string                `json:"list_id"`
	ListVersionHash string                `json:"list_version_hash"`
	EntryCount      int                   `json:"entry_count"`
	Entries         []rule.BlacklistEntry `json:"entries"`
	ResolvedAt      time.Time             `json:"resolved_at"`
}

// resolveBlacklist 按内容哈希返回名单内容（只对 service 角色开放）。
//
// 只读：不写库、不改条目；找不到（hash 与当前内容不符）/ 参数非法分别 404 / 400。
// 空名单是合法内容（空 entries + 其确定的 hash），返回 200 而非 404。
func (s *Server) resolveBlacklist(w http.ResponseWriter, r *http.Request) {
	var body resolveBlacklistRequest
	if err := decodeBody(w, r, &body); err != nil {
		writeInvalidParams(w, err)
		return
	}
	list, resolvedAt, err := s.blacklist.ResolveList(r.Context(), body.ListID, body.ListVersionHash)
	if err != nil {
		writeError(w, err)
		return
	}
	entries := list.Entries
	if entries == nil {
		entries = []rule.BlacklistEntry{}
	}
	writeJSON(w, http.StatusOK, resolveBlacklistBody{
		ListID:          list.ListID,
		ListVersionHash: body.ListVersionHash,
		EntryCount:      len(entries),
		Entries:         entries,
		ResolvedAt:      resolvedAt,
	})
}

func (s *Server) submitAppeal(w http.ResponseWriter, r *http.Request) {
	var body appealBody
	if err := decodeBody(w, r, &body); err != nil {
		writeInvalidParams(w, err)
		return
	}
	rec, err := s.blacklist.SubmitAppeal(r.Context(), rule.AppealRequest{
		Symbol: r.PathValue("symbol"),
		Reason: body.Reason,
		Actor:  actorOf(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (s *Server) approveAppeal(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeBody(w, r, &body); err != nil {
		writeInvalidParams(w, err)
		return
	}
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil || seq <= 0 {
		writeInvalidParams(w, errors.New("appeal seq must be a positive integer"))
		return
	}
	rec, err := s.blacklist.ApproveAppeal(r.Context(), rule.ApproveAppealRequest{
		Symbol: r.PathValue("symbol"),
		Seq:    seq,
		Actor:  actorOf(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) removeBlacklistEntry(w http.ResponseWriter, r *http.Request) {
	var body removalBody
	if err := decodeBody(w, r, &body); err != nil {
		writeInvalidParams(w, err)
		return
	}
	rec, err := s.blacklist.Remove(r.Context(), rule.RemovalRequest{
		Symbol:      r.PathValue("symbol"),
		Reason:      body.Reason,
		ApprovalSeq: body.ApprovalSeq,
		Actor:       actorOf(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) listBlacklistReviews(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	// 复核面今天只寻址默认名单：URL 里没有名单维度，命中哪份名单由领域常量钉死
	// （多名单复核随 I-V31.P3/P5 扩 URL 时再从这里拆出）。
	reviews, err := s.blacklist.History(r.Context(), rule.DefaultBlacklistListID, symbol)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reviewsBody{Symbol: symbol, Reviews: reviews, Count: len(reviews)})
}
