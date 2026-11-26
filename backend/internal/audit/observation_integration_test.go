package audit

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"campusclaw/internal/config"
	appdb "campusclaw/internal/db"
)

// skill-observability/终态事实及幂等计数: exercise real InnoDB commit,
// rollback and concurrent duplicate delivery; never use production data.
func TestRealObservationTransactions(t *testing.T) {
	if os.Getenv("PHASE33_INTEGRATION") != "1" {
		t.Skip("requires owned Phase3.3 synthetic MySQL")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("configuration", err)
	}
	conn, err := appdb.Open(cfg)
	if err != nil {
		t.Fatal("open", err)
	}
	t.Cleanup(func() { conn.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err = appdb.Migrate(ctx, conn); err != nil {
		t.Fatal("migration", err)
	}
	prefix := fmt.Sprintf("p33-review-%d", time.Now().UnixNano())
	res, err := conn.ExecContext(ctx, `INSERT INTO classes(name) VALUES(?)`, prefix)
	if err != nil {
		t.Fatal(err)
	}
	classID, _ := res.LastInsertId()
	res, err = conn.ExecContext(ctx, `INSERT INTO users(username,password_hash,role,class_id) VALUES(?,'synthetic-nonlogin-hash','student',?)`, prefix, classID)
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := res.LastInsertId()
	t.Cleanup(func() {
		conn.Exec(`DELETE FROM audit_logs WHERE class_id=?`, classID)
		conn.Exec(`DELETE FROM skill_observations WHERE logical_call_id LIKE ?`, prefix+"%")
		conn.Exec(`DELETE FROM users WHERE id=?`, userID)
		conn.Exec(`DELETE FROM classes WHERE id=?`, classID)
	})
	duration := 17
	entry := Entry{OperatorID: userID, OperatorUsername: prefix, OperatorRole: "student", ClassID: classID, Operation: "skill.terminal", ObjectType: "task", ObjectID: prefix, ResultStatus: StatusSuccess, SkillKey: "grade", DurationMS: &duration, Usage: map[string]any{"usage_status": "known", "total_tokens": 11}, RequestID: prefix}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := conn.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	t.Run("rollback-removes-both-fact-and-seven-column-audit", func(t *testing.T) {
		id := prefix + "-rollback"
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = ObserveTx(ctx, tx, id, entry); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		if count(`SELECT COUNT(*) FROM skill_observations WHERE logical_call_id=?`, id) != 0 || count(`SELECT COUNT(*) FROM audit_logs WHERE class_id=?`, classID) != 0 {
			t.Fatal("rollback leaked partial evidence")
		}
	})
	t.Run("audit-rejection-cannot-leave-terminal-fact", func(t *testing.T) {
		bad := entry
		bad.Usage = map[string]any{"large": strings.Repeat("x", 3000)}
		id := prefix + "-audit-fail"
		if err := NewStore(conn).Observe(ctx, id, bad); err == nil {
			t.Fatal("oversized audit must fail")
		}
		if count(`SELECT COUNT(*) FROM skill_observations WHERE logical_call_id=?`, id) != 0 {
			t.Fatal("audit failure committed fact")
		}
	})
	t.Run("concurrent-repeated-terminal-is-one-fact-one-audit", func(t *testing.T) {
		id := prefix + "-duplicate"
		var wg sync.WaitGroup
		failures := make(chan error, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); failures <- NewStore(conn).Observe(ctx, id, entry) }()
		}
		wg.Wait()
		close(failures)
		for err := range failures {
			if err != nil {
				t.Fatal(err)
			}
		}
		if count(`SELECT COUNT(*) FROM skill_observations WHERE logical_call_id=?`, id) != 1 {
			t.Fatal("duplicate terminal fact")
		}
		if count(`SELECT COUNT(*) FROM audit_logs WHERE class_id=?`, classID) != 1 {
			t.Fatal("duplicate terminal audit")
		}
		var status, skill, usage, request string
		var ms int
		if err := conn.QueryRowContext(ctx, `SELECT result_status,skill_key,duration_ms,usage_json,request_id FROM audit_logs WHERE class_id=?`, classID).Scan(&status, &skill, &ms, &usage, &request); err != nil {
			t.Fatal(err)
		}
		if status != "success" || skill != "grade" || ms != 17 || request != prefix || !strings.Contains(usage, "11") {
			t.Fatal("incorrect terminal audit metadata")
		}
		// Reinitializing an existing synthetic DB must retain observations, audits,
		// and unrelated existing users rather than reset tables.
		for i := 0; i < 2; i++ {
			if err := appdb.Migrate(ctx, conn); err != nil {
				t.Fatal("repeat migration", err)
			}
		}
		if count(`SELECT COUNT(*) FROM skill_observations WHERE logical_call_id=?`, id) != 1 || count(`SELECT COUNT(*) FROM audit_logs WHERE class_id=?`, classID) != 1 || count(`SELECT COUNT(*) FROM users WHERE id=?`, userID) != 1 {
			t.Fatal("migration lost existing synthetic data")
		}
	})
}
