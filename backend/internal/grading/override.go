package grading

import (
	"campusclaw/internal/audit"
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"
)

var ErrConflict = errors.New("version_conflict")

type Override struct {
	SubmissionVersion int
	BaseRevision      int
	Score             int
}

func (s *Service) GradeResult(ctx context.Context, a Actor, id int64) (*Result, error) {
	sub, err := s.store.GetSubmission(ctx, id)
	if err != nil {
		return nil, gradeStoreError(err)
	}
	if sub.ClassID != a.ClassID || (a.Role != "teacher" && sub.StudentID != a.ID) {
		return nil, ErrNotFound
	}
	result, err := s.store.GetResult(ctx, sub.ID, sub.Version)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, ErrUnavailable
	}
	return &result, nil
}
func gradeStoreError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return ErrNotFound
	}
	return ErrUnavailable
}

func (s *Service) Override(ctx context.Context, a Actor, id int64, req Override) (Result, error) {
	if a.Role != "teacher" {
		return Result{}, ErrForbidden
	}
	if req.Score < 0 || req.Score > 100 || req.SubmissionVersion < 1 || req.BaseRevision < 0 {
		return Result{}, ErrInvalid
	}
	result, err := s.store.override(ctx, a, id, req)
	if err != nil {
		status := audit.StatusFailure
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
			status = audit.StatusDenied
		}
		_ = audit.NewStore(s.store.db).Append(ctx, audit.Entry{OperatorID: a.ID, OperatorUsername: a.Username, OperatorRole: a.Role, ClassID: a.ClassID, Operation: "grade.override", ObjectType: "submission", ObjectID: strconv.FormatInt(id, 10), ResultStatus: status, SkillKey: "grade"})
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrConflict) {
			return Result{}, err
		}
		return Result{}, ErrUnavailable
	}
	return result, nil
}

func (s *Store) override(ctx context.Context, a Actor, id int64, req Override) (Result, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	sub, err := lockSubmission(ctx, tx, id)
	if err != nil {
		return Result{}, err
	}
	if sub.ClassID != a.ClassID {
		return Result{}, ErrNotFound
	}
	if sub.Version != req.SubmissionVersion {
		return Result{}, ErrConflict
	}
	var revision int
	err = tx.QueryRowContext(ctx, `SELECT revision FROM grade_results WHERE submission_id=? AND version=? FOR UPDATE`, id, sub.Version).Scan(&revision)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Result{}, err
	}
	if revision != req.BaseRevision {
		return Result{}, ErrConflict
	}
	if errors.Is(err, sql.ErrNoRows) {
		var taskID sql.NullString
		err = tx.QueryRowContext(ctx, `SELECT task_id FROM grade_tasks WHERE submission_id=? AND submission_version=? ORDER BY id LIMIT 1`, id, sub.Version).Scan(&taskID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return Result{}, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO grade_results(submission_id,version,idempotency_key,score,feedback,task_id,graded_at,score_source,revision)
  VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(),'teacher',1)`, id, sub.Version, IdempotencyKey(id, sub.Version), req.Score, "", taskID)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE grade_results SET score=?,score_source='teacher',revision=revision+1,graded_at=UTC_TIMESTAMP() WHERE submission_id=? AND version=?`, req.Score, id, sub.Version)
	}
	if err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE submissions SET status='graded',updated_at=UTC_TIMESTAMP() WHERE id=?`, id); err != nil {
		return Result{}, err
	}
	if err = audit.AppendTx(ctx, tx, audit.Entry{OperatorID: a.ID, OperatorUsername: a.Username, OperatorRole: a.Role, ClassID: a.ClassID, Operation: "grade.override", ObjectType: "submission", ObjectID: strconv.FormatInt(id, 10), ResultStatus: audit.StatusSuccess, SkillKey: "grade", Usage: map[string]any{"revision": revision + 1}}); err != nil {
		return Result{}, err
	}
	var result Result
	if err = tx.QueryRowContext(ctx, `SELECT submission_id,version,score,feedback,COALESCE(task_id,''),graded_at,score_source,revision FROM grade_results WHERE submission_id=? AND version=?`, id, sub.Version).Scan(&result.SubmissionID, &result.Version, &result.Score, &result.Feedback, &result.TaskID, &result.GradedAt, &result.ScoreSource, &result.Revision); err != nil {
		return Result{}, err
	}
	if err = tx.Commit(); err != nil {
		return Result{}, err
	}
	return result, nil
}

func lockSubmission(ctx context.Context, tx *sql.Tx, id int64) (Submission, error) {
	var sub Submission
	err := tx.QueryRowContext(ctx, `SELECT id,assignment_id,student_id,class_id,body,version,status,created_at,updated_at FROM submissions WHERE id=? FOR UPDATE`, id).Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.ClassID, &sub.Body, &sub.Version, &sub.Status, &sub.CreatedAt, &sub.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return sub, ErrNotFound
	}
	return sub, err
}

func (s *Store) commitModel(ctx context.Context, task Task, score ScoreResult) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	sub, err := lockSubmission(ctx, tx, task.SubmissionID)
	if err != nil {
		return err
	}
	if sub.Version != task.SubmissionVersion {
		return ErrConflict
	}
	var currentStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM grade_tasks WHERE task_id=?`, task.TaskID).Scan(&currentStatus); err != nil {
		return err
	}
	if IsTerminal(currentStatus) {
		return tx.Commit()
	}
	var source string
	err = tx.QueryRowContext(ctx, `SELECT score_source FROM grade_results WHERE submission_id=? AND version=? FOR UPDATE`, sub.ID, sub.Version).Scan(&source)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO grade_results(submission_id,version,idempotency_key,score,feedback,task_id,graded_at,score_source,revision) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(),'model',1)`, sub.ID, sub.Version, IdempotencyKey(sub.ID, sub.Version), score.Score, score.Feedback, task.TaskID)
		if err != nil {
			return err
		}
	}
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM grade_tasks WHERE task_id=?`, task.TaskID).Scan(&status); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE grade_tasks SET status='succeeded',error=NULL,finished_at=UTC_TIMESTAMP(),updated_at=UTC_TIMESTAMP() WHERE task_id=?`, task.TaskID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE submissions SET status='graded',updated_at=UTC_TIMESTAMP() WHERE id=?`, sub.ID); err != nil {
		return err
	}
	if status != StatusSucceeded {
		code := ""
		if source == "teacher" {
			code = "model_discarded"
		}
		if err = audit.AppendTx(ctx, tx, audit.Entry{OperatorUsername: "worker", OperatorRole: "system", ClassID: sub.ClassID, Operation: "grade.model", ObjectType: "submission", ObjectID: strconv.FormatInt(sub.ID, 10), ResultStatus: audit.StatusSuccess, SkillKey: "grade", ErrorCode: code}); err != nil {
			return err
		}
	}
	duration := int(time.Since(task.CreatedAt).Milliseconds())
	usage := score.Usage
	if usage == nil {
		usage = map[string]any{"usage_status": "unknown"}
	}
	if err = audit.ObserveTx(ctx, tx, task.TaskID, audit.Entry{OperatorID: task.StudentID, OperatorUsername: "worker", OperatorRole: "system", ClassID: sub.ClassID, Operation: "skill.terminal", ObjectType: "task", ObjectID: task.TaskID, ResultStatus: audit.StatusSuccess, SkillKey: "grade", DurationMS: &duration, Usage: usage, RequestID: task.TaskID}); err != nil {
		return err
	}
	return tx.Commit()
}
