package grading

import (
	"context"
	"os"
	"testing"
	"time"

	"campusclaw/internal/audit"
	"campusclaw/internal/config"
	appdb "campusclaw/internal/db"
	"github.com/oklog/ulid/v2"
)

// skill-observability/终态事实及幂等计数: stale attempts must never
// overwrite an already persisted terminal or disagree with its audit fact.
func TestRealObservationStaleAttempts(t *testing.T) {
	if os.Getenv("PHASE33_INTEGRATION") != "1" {
		t.Skip("requires owned Phase3.3 synthetic MySQL")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := appdb.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err = appdb.Migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	var student, classID int64
	if err = conn.QueryRowContext(ctx, `SELECT id,class_id FROM users WHERE username='student_a1'`).Scan(&student, &classID); err != nil {
		t.Fatal(err)
	}
	store := NewStore(conn, cfg)
	for _, first := range []string{"success", "failure"} {
		t.Run(first+"-then-stale-opposite", func(t *testing.T) {
			res, err := conn.ExecContext(ctx, `INSERT INTO assignments(class_id,title,published) VALUES(?,'isolated stale attempt review',0)`, classID)
			if err != nil {
				t.Fatal(err)
			}
			assignment, _ := res.LastInsertId()
			res, err = conn.ExecContext(ctx, `INSERT INTO submissions(assignment_id,student_id,class_id,body,version,status,created_at,updated_at) VALUES(?,?,?,'synthetic stale attempt',1,'grading',UTC_TIMESTAMP(),UTC_TIMESTAMP())`, assignment, student, classID)
			if err != nil {
				t.Fatal(err)
			}
			submission, _ := res.LastInsertId()
			id := ulid.Make().String()
			// No outbox is created: only this test can execute this fixture.
			_, err = conn.ExecContext(ctx, `INSERT INTO grade_tasks(task_id,submission_id,submission_version,class_id,student_id,status,attempts,max_attempts,idempotency_key,created_at,updated_at) VALUES(?,?,1,?,?,'running',1,5,?,UTC_TIMESTAMP(),UTC_TIMESTAMP())`, id, submission, classID, student, IdempotencyKey(submission, 1))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				conn.Exec(`DELETE FROM audit_logs WHERE object_id=? OR (object_type='submission' AND object_id=?)`, id, submission)
				conn.Exec(`DELETE FROM skill_observations WHERE logical_call_id=?`, id)
				conn.Exec(`DELETE FROM grade_results WHERE submission_id=?`, submission)
				conn.Exec(`DELETE FROM grade_tasks WHERE task_id=?`, id)
				conn.Exec(`DELETE FROM submissions WHERE id=?`, submission)
				conn.Exec(`DELETE FROM assignments WHERE id=?`, assignment)
			})
			job, err := store.GetTaskByID(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			score := ScoreResult{Score: 37, Feedback: "synthetic accepted result", Usage: map[string]any{"usage_status": "known", "total_tokens": 7}}
			fail := func() error {
				_, err := store.MarkFailure(ctx, job, StatusFailed, "synthetic permanent failure", 0)
				return err
			}
			succeed := func() error { return store.MarkSucceeded(ctx, job, score) }
			var wantTask, wantFact string
			if first == "success" {
				err = succeed()
				wantTask = StatusSucceeded
				wantFact = audit.StatusSuccess
			} else {
				err = fail()
				wantTask = StatusFailed
				wantFact = audit.StatusFailure
			}
			if err != nil {
				t.Fatal(err)
			}
			before, err := store.GetTaskByID(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if first == "success" {
				err = fail()
			} else {
				err = succeed()
			}
			if err != nil {
				t.Fatal(err)
			}
			after, err := store.GetTaskByID(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if before.Status != wantTask || after.Status != wantTask || before.Attempts != after.Attempts || before.Error != after.Error {
				t.Fatal("stale attempt mutated terminal", before.Status, after.Status)
			}
			var facts, audits, results int
			if err = conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM skill_observations WHERE logical_call_id=? AND result_status=?`, id, wantFact).Scan(&facts); err != nil {
				t.Fatal(err)
			}
			if err = conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE object_id=? AND operation='skill.terminal' AND result_status=?`, id, wantFact).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if err = conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM grade_results WHERE submission_id=?`, submission).Scan(&results); err != nil {
				t.Fatal(err)
			}
			expectedResults := 0
			if first == "success" {
				expectedResults = 1
				r, err := store.GetResult(ctx, submission, 1)
				if err != nil || r.Score != 37 {
					t.Fatal("stale attempt changed result", err)
				}
			}
			if facts != 1 || audits != 1 || results != expectedResults {
				t.Fatal("terminal/fact/result disagreement", facts, audits, results)
			}
		})
	}
}
