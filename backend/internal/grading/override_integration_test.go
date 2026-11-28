package grading

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"

	"campusclaw/internal/config"
	appdb "campusclaw/internal/db"
)

// Explicit real MySQL test run is required in addition to default unit gates.
func TestRealTeacherOverrideTransactions(t *testing.T) {
	if os.Getenv("PHASE32_INTEGRATION") != "1" {
		t.Skip("requires owned Phase3.2 MySQL")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("configuration", err)
	}
	conn, err := appdb.Open(cfg)
	if err != nil {
		t.Fatal("open")
	}
	defer conn.Close()
	ctx := context.Background()
	if err = appdb.Migrate(ctx, conn); err != nil {
		t.Fatal("repeat migration", err)
	}
	var teacher, student, class, assignment int64
	if err = conn.QueryRow(`SELECT id,class_id FROM users WHERE username='teacher_a'`).Scan(&teacher, &class); err != nil {
		t.Fatal(err)
	}
	if err = conn.QueryRow(`SELECT id FROM users WHERE username='student_a1'`).Scan(&student); err != nil {
		t.Fatal(err)
	}
	if err = conn.QueryRow(`SELECT id FROM assignments WHERE class_id=? LIMIT 1`, class).Scan(&assignment); err != nil {
		t.Fatal(err)
	}
	service := NewService(conn, cfg)
	actor := Actor{ID: teacher, ClassID: class, Role: "teacher", Username: "synthetic_teacher"}
	create := func(task bool) (int64, Task) {
		t.Helper()
		var version int
		if err := conn.QueryRow(`SELECT COALESCE(MAX(version),0)+1 FROM submissions WHERE assignment_id=? AND student_id=?`, assignment, student).Scan(&version); err != nil {
			t.Fatal(err)
		}
		res, err := conn.Exec(`INSERT INTO submissions(assignment_id,student_id,class_id,body,version,status,created_at,updated_at) VALUES(?,?,?,'synthetic wrong',?,'submitted',UTC_TIMESTAMP(),UTC_TIMESTAMP())`, assignment, student, class, version)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		if !task {
			return id, Task{SubmissionID: id, SubmissionVersion: version}
		}
		sub, _ := service.store.GetSubmission(ctx, id)
		job, _, _, err := service.store.EnqueueGrade(ctx, sub)
		if err != nil {
			t.Fatal(err)
		}
		// Suppress dispatcher for these controlled test tasks: no broker publish.
		if _, err = conn.Exec(`UPDATE outbox_messages SET status='published',published_at=UTC_TIMESTAMP() WHERE idempotency_key=?`, IdempotencyKey(id, version)); err != nil {
			t.Fatal(err)
		}
		return id, job
	}
	t.Run("teacher-first-null-task-and-CAS", func(t *testing.T) {
		id, job := create(false)
		result, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, 0, 88})
		if err != nil || result.ScoreSource != "teacher" || result.Revision != 1 {
			t.Fatal(result, err)
		}
		var task sql.NullString
		if err = conn.QueryRow(`SELECT task_id FROM grade_results WHERE submission_id=?`, id).Scan(&task); err != nil || task.Valid {
			t.Fatal(task, err)
		}
		if _, err = service.Override(ctx, actor, id, Override{job.SubmissionVersion, 0, 90}); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	})
	for _, order := range []string{"teacher-first", "model-first", "concurrent"} {
		t.Run(order, func(t *testing.T) {
			for n := 0; n < 10; n++ {
				id, job := create(true)
				if order == "model-first" {
					if err := service.store.MarkSucceeded(ctx, job, ScoreResult{Score: 10, Feedback: "synthetic model"}); err != nil {
						t.Fatal(err)
					}
				}
				revision := 0
				if order == "model-first" {
					revision = 1
				}
				if order == "concurrent" {
					start := make(chan struct{})
					done := make(chan error, 2)
					go func() {
						<-start
						done <- service.store.MarkSucceeded(ctx, job, ScoreResult{Score: 10, Feedback: "synthetic model"})
					}()
					go func() {
						<-start
						_, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, 0, 88})
						if errors.Is(err, ErrConflict) {
							_, err = service.Override(ctx, actor, id, Override{job.SubmissionVersion, 1, 88})
						}
						done <- err
					}()
					close(start)
					for j := 0; j < 2; j++ {
						if err := <-done; err != nil {
							t.Fatal(err)
						}
					}
				} else {
					if _, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, revision, 88}); err != nil {
						t.Fatal(err)
					}
					if err := service.store.MarkSucceeded(ctx, job, ScoreResult{Score: 10, Feedback: "late model"}); err != nil {
						t.Fatal(err)
					}
				}
				before, err := service.store.GetResult(ctx, id, job.SubmissionVersion)
				if err != nil || before.Score != 88 || before.ScoreSource != "teacher" {
					t.Fatal(before, err)
				}
				if err = service.store.MarkSucceeded(ctx, job, ScoreResult{Score: 12, Feedback: "duplicate"}); err != nil {
					t.Fatal(err)
				}
				after, _ := service.store.GetResult(ctx, id, job.SubmissionVersion)
				if before != after {
					t.Fatal("duplicate mutated teacher result", before, after)
				}
			}
		})
	}
	t.Run("two-teachers-exactly-one-wins", func(t *testing.T) {
		for n := 0; n < 10; n++ {
			id, job := create(false)
			if _, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, 0, 10}); err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			var wg sync.WaitGroup
			errs := make(chan error, 2)
			for _, score := range []int{88, 90} {
				wg.Add(1)
				go func(score int) {
					defer wg.Done()
					<-start
					_, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, 1, score})
					errs <- err
				}(score)
			}
			close(start)
			wg.Wait()
			close(errs)
			ok, conflict := 0, 0
			for err := range errs {
				if err == nil {
					ok++
				} else if errors.Is(err, ErrConflict) {
					conflict++
				} else {
					t.Fatal(err)
				}
			}
			if ok != 1 || conflict != 1 {
				t.Fatal(ok, conflict)
			}
			result, err := service.store.GetResult(ctx, id, job.SubmissionVersion)
			if err != nil || result.Revision != 2 {
				t.Fatal(result, err)
			}
		}
	})
	t.Run("model-failure-preserves-teacher", func(t *testing.T) {
		id, job := create(true)
		if _, err := service.Override(ctx, actor, id, Override{job.SubmissionVersion, 0, 88}); err != nil {
			t.Fatal(err)
		}
		before, _ := service.store.GetResult(ctx, id, job.SubmissionVersion)
		if _, err := service.store.MarkFailure(ctx, job, StatusDead, "synthetic model unavailable", 0); err != nil {
			t.Fatal(err)
		}
		after, err := service.store.GetResult(ctx, id, job.SubmissionVersion)
		task, taskErr := service.store.GetTaskByID(ctx, job.TaskID)
		if err != nil || taskErr != nil || before != after || task.Status != StatusSucceeded {
			t.Fatal(before, after, task, err, taskErr)
		}
	})
	t.Run("audit-failure-rolls-back-everything", func(t *testing.T) {
		id, job := create(false)
		var before int
		conn.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE result_status='success'`).Scan(&before)
		// A non-existent audit operator forces the real FK failure after result write.
		invalidActor := actor
		invalidActor.ID = 9223372036854770000
		if _, err := service.Override(ctx, invalidActor, id, Override{job.SubmissionVersion, 0, 88}); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
		var count, after int
		conn.QueryRow(`SELECT COUNT(*) FROM grade_results WHERE submission_id=?`, id).Scan(&count)
		conn.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE result_status='success'`).Scan(&after)
		if count != 0 || before != after {
			t.Fatal("partial result or audit", count, before, after)
		}
	})
}
