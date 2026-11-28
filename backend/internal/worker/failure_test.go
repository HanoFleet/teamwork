package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"campusclaw/internal/grading"
	"campusclaw/internal/queue"

	amqp "github.com/rabbitmq/amqp091-go"
)

type failureStore struct {
	taskStore
	task  grading.Task
	retry time.Duration
}

func (s *failureStore) MarkFailure(_ context.Context, task grading.Task, status, _ string, retry time.Duration) (bool, error) {
	if grading.IsTerminal(s.task.Status) {
		return false, nil
	}
	task.Status = status
	s.task, s.retry = task, retry
	return true, nil
}

func (s *failureStore) GetTaskByID(context.Context, string) (grading.Task, error) { return s.task, nil }

type recordedPublication struct {
	taskBroker
	key     string
	payload queue.Payload
	count   int
}

func (b *recordedPublication) Publish(_ context.Context, key string, payload queue.Payload) error {
	b.key, b.payload = key, payload
	b.count++
	return nil
}

// async-grading / failure classification, backoff and dead-letter delivery.
func TestFailureRoutesRetryAndDeadLetter(t *testing.T) {
	ctx := context.Background()
	store := &failureStore{}
	broker := &recordedPublication{}
	var logs bytes.Buffer
	w := Worker{store: store, broker: broker, logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	cause := errors.New("fixture model-rate-limited")
	task := grading.Task{TaskID: "fixture-task", SubmissionID: 1, SubmissionVersion: 2, StudentID: 3, MaxAttempts: 5}
	for i, seconds := range []int{1, 2, 4, 8, 16} {
		task.Attempts = i + 1
		task.Status = grading.StatusRunning
		wantStatus, wantKey := grading.StatusPending, queue.RetryRoutingKey(seconds)
		if task.Attempts == task.MaxAttempts {
			wantStatus, wantKey = grading.StatusDead, queue.KeyDead
		}
		w.fail(ctx, amqp.Delivery{}, task, cause, true, time.Now())
		if store.task.Status != wantStatus || store.retry != time.Duration(seconds)*time.Second ||
			broker.key != wantKey || broker.count != task.Attempts {
			t.Fatalf("attempt %d: status=%s retry=%s route=%q publications=%d", task.Attempts, store.task.Status, store.retry, broker.key, broker.count)
		}
	}
	if broker.payload.TaskID != task.TaskID || broker.payload.SubmissionID != task.SubmissionID ||
		broker.payload.SubmissionVersion != task.SubmissionVersion || broker.payload.Error != cause.Error() {
		t.Fatal("dead letter lost task details")
	}
	var event map[string]any
	decoder := json.NewDecoder(&logs)
	for i := 0; i < task.MaxAttempts; i++ {
		event = make(map[string]any)
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		for _, value := range event {
			if value == cause.Error() {
				t.Fatal("worker log contains the raw failure reason")
			}
		}
	}
	if event["task_id"] != task.TaskID || event["status"] != grading.StatusDead ||
		event["submission_id"] != float64(task.SubmissionID) || event["student_id"] != float64(task.StudentID) ||
		event["attempts"] != float64(task.Attempts) || event["duration_ms"] == nil {
		t.Fatalf("invalid final worker event: %v", event)
	}
	w.fail(ctx, amqp.Delivery{}, task, cause, true, time.Now())
	if broker.count != task.MaxAttempts {
		t.Fatal("a stale terminal delivery published again")
	}
}
