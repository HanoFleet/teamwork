package worker

import (
	"campusclaw/internal/audit"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"campusclaw/internal/config"
	"campusclaw/internal/grading"
	"campusclaw/internal/queue"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Worker struct {
	store  taskStore
	broker taskBroker
	cfg    config.Config
	logger *slog.Logger
}

type taskStore interface {
	GetTaskByID(context.Context, string) (grading.Task, error)
	GetResult(context.Context, int64, int) (grading.Result, error)
	GetSubmissionVersion(context.Context, int64, int) (grading.Submission, error)
	MarkRunning(context.Context, grading.Task) (grading.Task, error)
	MarkSucceeded(context.Context, grading.Task, grading.ScoreResult) error
	MarkFailure(context.Context, grading.Task, string, string, time.Duration) (bool, error)
}

type taskBroker interface {
	Consume(context.Context, string) (<-chan amqp.Delivery, error)
	Publish(context.Context, string, queue.Payload) error
}

func New(store *grading.Store, broker *queue.Broker, cfg config.Config, logger *slog.Logger) *Worker {
	return &Worker{store: store, broker: broker, cfg: cfg, logger: logger}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		msgs, err := w.broker.Consume(ctx, w.cfg.QueueGrade)
		if err != nil {
			w.log("worker_connect", map[string]any{"reason": err.Error()})
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
			}
			continue
		}
		w.log("worker_consume", map[string]any{"queue": w.cfg.QueueGrade})
	consume:
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case msg, ok := <-msgs:
				if !ok {
					break consume
				}
				w.handle(ctx, msg)
			}
		}
	}
}

func (w *Worker) handle(ctx context.Context, msg amqp.Delivery) {
	started := time.Now()
	var payload queue.Payload
	if err := json.Unmarshal(msg.Body, &payload); err != nil {
		w.log("worker_invalid_payload", map[string]any{"reason": err.Error()})
		_ = msg.Ack(false)
		return
	}
	task, err := w.store.GetTaskByID(ctx, payload.TaskID)
	if err != nil {
		if errors.Is(err, grading.ErrNotFound) {
			_ = msg.Ack(false)
			return
		}
		w.log("worker_load_task", map[string]any{"task_id": payload.TaskID, "reason": err.Error()})
		_ = msg.Nack(false, true)
		return
	}
	fields := map[string]any{
		"task_id":       task.TaskID,
		"submission_id": task.SubmissionID,
		"student_id":    task.StudentID,
		"status":        task.Status,
		"attempts":      task.Attempts,
	}
	if grading.IsTerminal(task.Status) {
		_ = msg.Ack(false)
		w.log("worker_skip_terminal", fields)
		return
	}
	if _, err := w.store.GetResult(ctx, task.SubmissionID, task.SubmissionVersion); err == nil {
		if err := w.store.MarkSucceeded(ctx, task, grading.ScoreResult{}); err != nil {
			_ = msg.Nack(false, true)
			return
		}
		_ = msg.Ack(false)
		w.log("worker_result_exists", fields)
		return
	}

	running, err := w.store.MarkRunning(ctx, task)
	if err != nil {
		w.log("worker_mark_running", map[string]any{"task_id": task.TaskID, "reason": err.Error()})
		_ = msg.Nack(false, true)
		return
	}
	if grading.IsTerminal(running.Status) {
		_ = msg.Ack(false)
		return
	}
	sub, err := w.store.GetSubmissionVersion(ctx, running.SubmissionID, running.SubmissionVersion)
	if err != nil {
		w.fail(ctx, msg, running, err, !errors.Is(err, grading.ErrNotFound), started)
		return
	}
	callCtx, usageCapture := audit.Capture(ctx, strings.HasPrefix(strings.ToLower(w.cfg.ChatURL), "local"))
	scoreCtx, cancel := context.WithTimeout(callCtx, w.cfg.GradeModelTimeout+w.cfg.GradeLocalDelay+time.Second)
	score, scoreErr := grading.Score(scoreCtx, w.cfg, sub.Body)
	if score.Usage != nil {
		audit.RecordUsage(scoreCtx, w.cfg.ChatModel, score.Usage)
	}
	score.Usage = usageCapture.Value()
	cancel()
	if scoreErr != nil {
		transient := errors.Is(scoreErr, grading.ErrTransient)
		w.fail(callCtx, msg, running, scoreErr, transient, started)
		return
	}
	if err := w.store.MarkSucceeded(ctx, running, score); err != nil {
		w.log("worker_mark_succeeded", map[string]any{"task_id": running.TaskID, "reason": err.Error()})
		_ = msg.Nack(false, true)
		return
	}
	if current, err := w.store.GetTaskByID(ctx, running.TaskID); err != nil {
		_ = msg.Nack(false, true)
		return
	} else if current.Status != grading.StatusSucceeded {
		fields["status"] = current.Status
		w.log("worker_skip_terminal", fields)
		_ = msg.Ack(false)
		return
	}
	fields["status"] = grading.StatusSucceeded
	fields["attempts"] = running.Attempts
	fields["duration_ms"] = time.Since(started).Milliseconds()
	w.log("worker_succeeded", fields)
	_ = msg.Ack(false)
}

func (w *Worker) fail(ctx context.Context, msg amqp.Delivery, task grading.Task, cause error, transient bool, started time.Time) {
	next, err := grading.OnFailure(grading.StatusRunning, task.Attempts, task.MaxAttempts, transient)
	if err != nil {
		next = grading.StatusFailed
	}
	retry := time.Duration(grading.RetrySecondsForAttempt(task.Attempts)) * time.Second
	jitter := time.Duration(0)
	if w.cfg.GradeJitter > 0 {
		maxMS := int(w.cfg.GradeJitter / time.Millisecond)
		if maxMS > 0 {
			jitter = time.Duration(rand.Intn(maxMS+1)) * time.Millisecond
		}
	}
	applied, err := w.store.MarkFailure(ctx, task, next, cause.Error(), retry+jitter)
	if err != nil {
		w.log("worker_mark_failure", map[string]any{"task_id": task.TaskID, "reason": err.Error()})
		_ = msg.Nack(false, true)
		return
	}
	if !applied {
		_ = msg.Ack(false)
		return
	}
	if next == grading.StatusPending {
		if current, err := w.store.GetTaskByID(ctx, task.TaskID); err == nil && grading.IsTerminal(current.Status) {
			_ = msg.Ack(false)
			return
		}
	}
	payload := queue.Payload{
		TaskID:            task.TaskID,
		SubmissionID:      task.SubmissionID,
		SubmissionVersion: task.SubmissionVersion,
		Error:             cause.Error(),
	}
	switch next {
	case grading.StatusPending:
		key := queue.RetryRoutingKey(grading.RetrySecondsForAttempt(task.Attempts))
		if err := w.broker.Publish(ctx, key, payload); err != nil {
			w.log("worker_retry_publish", map[string]any{"task_id": task.TaskID, "reason": err.Error()})
		}
	case grading.StatusFailed, grading.StatusDead:
		if err := w.broker.Publish(ctx, queue.KeyDead, payload); err != nil {
			w.log("worker_dead_publish", map[string]any{"task_id": task.TaskID, "reason": err.Error()})
		}
	}
	w.log("worker_failed", map[string]any{
		"task_id":       task.TaskID,
		"submission_id": task.SubmissionID,
		"student_id":    task.StudentID,
		"status":        next,
		"attempts":      task.Attempts,
		"duration_ms":   time.Since(started).Milliseconds(),
	})
	_ = msg.Ack(false)
}

func (w *Worker) log(msg string, fields map[string]any) {
	if w.logger == nil {
		return
	}
	args := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	w.logger.Info(msg, args...)
}
