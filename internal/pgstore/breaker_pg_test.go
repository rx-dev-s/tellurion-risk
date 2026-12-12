package pgstore

// C3（backend-test-validity-audit-remediation-plan，2026-12-12）：PutBreaker 的
// PG 行为测试。
//
// 背景：`PutBreaker` 的 PG 实现含独立的 `INSERT ... ON CONFLICT DO NOTHING`、
// 冲突回读与载荷比较（action + scope + reason），而现有 breaker / HTTP 用例都
// 跑在 Memory Store 上。Memory 是覆盖写、单进程无并发；PG 腿直到真跑才暴露
// 「同键不同载荷被静默当作重放」「并发同键出现两条 created」这类缺陷。
//
// 需要 `RISK_TEST_DSN`（例：
// `postgres://postgres:postgres@127.0.0.1:5432/tellurion_risk_test?sslmode=disable`）。
// 未设置时显式 skip，保证单仓默认 `go test ./...` 不需要外部依赖。

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"tellurion-risk/internal/breaker"
	"tellurion-risk/internal/rule"
)

func TestPutBreaker_IdempotencyOnRealPG(t *testing.T) {
	dsn := requireTestDSN(t)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	breakerID := fmt.Sprintf("b-pg-%d", time.Now().UnixNano())
	// 清场只删本用例写入的 breaker_id（A2：不许无 WHERE 清表）。
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(),
			`DELETE FROM risk.circuit_orders WHERE breaker_id = $1`, breakerID)
	})

	store := New(db)
	base := time.Date(2026, 12, 12, 9, 30, 0, 0, time.UTC)
	cmd := breaker.Command{
		BreakerID: breakerID,
		Action:    breaker.ActionHalt,
		Scope:     rule.ScopeGlobal,
		Reason:    "manual halt",
		Ts:        base,
	}

	// ① 首次写入 → created=true。
	created, err := store.PutBreaker(ctx, cmd, base.Add(time.Second))
	if err != nil {
		t.Fatalf("first PutBreaker: %v", err)
	}
	if !created {
		t.Fatal("first PutBreaker created=false, want true")
	}

	// ② 同键同载荷重放（客户端重试会换 ts，载荷身份不含 ts）→ created=false、无错误。
	replay := cmd
	replay.Ts = base.Add(5 * time.Minute)
	created, err = store.PutBreaker(ctx, replay, base.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("replay same payload: %v", err)
	}
	if created {
		t.Fatal("replay same payload created=true, want false（已应用按成功处理）")
	}

	// ③ 同键不同载荷（只改 reason）→ ErrIdempotencyConflict，不许静默成功。
	conflict := cmd
	conflict.Reason = "different reason"
	created, err = store.PutBreaker(ctx, conflict, base.Add(6*time.Minute))
	if created {
		t.Fatal("conflicting payload created=true, want false")
	}
	if !errors.Is(err, breaker.ErrIdempotencyConflict) {
		t.Fatalf("conflicting payload err = %v, want ErrIdempotencyConflict", err)
	}

	// ④ 同键不同 action 同样必须冲突。
	badAction := cmd
	badAction.Action = breaker.ActionCancelAll
	if _, err := store.PutBreaker(ctx, badAction, base.Add(7*time.Minute)); !errors.Is(err, breaker.ErrIdempotencyConflict) {
		t.Fatalf("conflicting action err = %v, want ErrIdempotencyConflict", err)
	}

	// ⑤ 行仍在且只有一行（冲突不覆盖已有载荷），空 reason 也要能往返比较。
	var (
		rows       int
		action     string
		reason     string
		receivedAt time.Time
	)
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM risk.circuit_orders WHERE breaker_id = $1`, breakerID).Scan(&rows); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rows != 1 {
		t.Fatalf("rows for %s = %d, want 1（冲突不许写入第二行）", breakerID, rows)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT action, reason, received_at FROM risk.circuit_orders WHERE breaker_id = $1`,
		breakerID).Scan(&action, &reason, &receivedAt); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if action != string(cmd.Action) || reason != cmd.Reason {
		t.Fatalf("persisted payload = (%q, %q), want (%q, %q)", action, reason, cmd.Action, cmd.Reason)
	}
	if !receivedAt.Equal(base.Add(time.Second)) {
		t.Fatalf("received_at = %v, want %v（首次写入时刻不被重放覆盖）", receivedAt, base.Add(time.Second))
	}

	emptyReasonID := breakerID + "-empty"
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(),
			`DELETE FROM risk.circuit_orders WHERE breaker_id = $1`, emptyReasonID)
	})
	empty := breaker.Command{BreakerID: emptyReasonID, Action: breaker.ActionHalt, Scope: rule.ScopeAccount, Ts: base}
	if created, err := store.PutBreaker(ctx, empty, base); err != nil || !created {
		t.Fatalf("empty reason first write: created=%v err=%v", created, err)
	}
	if created, err := store.PutBreaker(ctx, empty, base.Add(time.Minute)); err != nil || created {
		t.Fatalf("empty reason replay: created=%v err=%v, want false/nil", created, err)
	}
}

// TestPutBreaker_ConcurrentSameKeyOnRealPG 钉住并发同键：恰好一条 created=true，
// 其余按重放处理；任何一条报错都说明 ON CONFLICT 的冲突回读路径在并发下不稳。
func TestPutBreaker_ConcurrentSameKeyOnRealPG(t *testing.T) {
	dsn := requireTestDSN(t)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	breakerID := fmt.Sprintf("b-pg-concurrent-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(),
			`DELETE FROM risk.circuit_orders WHERE breaker_id = $1`, breakerID)
	})

	store := New(db)
	cmd := breaker.Command{
		BreakerID: breakerID,
		Action:    breaker.ActionCancelAll,
		Scope:     rule.ScopeGlobal,
		Reason:    "concurrent",
		Ts:        time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
	}

	const workers = 8
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		created int
		errs    []error
	)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ok, err := store.PutBreaker(ctx, cmd, cmd.Ts.Add(time.Second))
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			if ok {
				created++
			}
		}()
	}
	close(start)
	wg.Wait()

	if len(errs) != 0 {
		t.Fatalf("concurrent PutBreaker errors: %v", errs)
	}
	if created != 1 {
		t.Fatalf("created count = %d, want exactly 1（并发同键只允许一条生效）", created)
	}
}
