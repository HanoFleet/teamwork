package audit

import (
	"context"
	"database/sql"
	"errors"
	"sync"
)

// UsageCapture belongs to one logical call, never to a shared gateway instance.
type UsageCapture struct {
	mu    sync.Mutex
	value map[string]any
}
type usageKey struct{}

func Capture(ctx context.Context, local bool) (context.Context, *UsageCapture) {
	state := "unknown"
	if local {
		state = "not_applicable"
	}
	c := &UsageCapture{value: map[string]any{"usage_status": state}}
	return context.WithValue(ctx, usageKey{}, c), c
}
func (c *UsageCapture) Value() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]any{}
	for k, v := range c.value {
		out[k] = v
	}
	return out
}
func RecordUsage(ctx context.Context, model string, usage map[string]any) {
	c, ok := ctx.Value(usageKey{}).(*UsageCapture)
	if !ok {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value = map[string]any{"model": model, "usage_status": "unknown"}
	for _, k := range []string{"prompt_tokens", "completion_tokens", "total_tokens"} {
		if v, ok := usage[k].(float64); ok && v >= 0 && v == float64(int64(v)) {
			c.value[k] = int64(v)
			c.value["usage_status"] = "known"
		}
	}
}

// ObserveTx atomically adds one immutable terminal fact and its seven-column
// audit payload. A duplicate logical call cannot add a second audit/counter.
func ObserveTx(ctx context.Context, tx *sql.Tx, id string, e Entry) error {
	if id == "" || (e.SkillKey != "grade" && e.SkillKey != "guide" && e.SkillKey != "explain") || (e.ResultStatus != StatusSuccess && e.ResultStatus != StatusFailure && e.ResultStatus != StatusDenied) {
		return errors.New("invalid observation")
	}
	var duration any
	if e.DurationMS != nil {
		duration = *e.DurationMS
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO skill_observations(logical_call_id,event_kind,skill_key,result_status,duration_ms,created_at) VALUES (?,'terminal',?,?,?,UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE logical_call_id=logical_call_id`, id, e.SkillKey, e.ResultStatus, duration)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	usage := map[string]any{}
	for k, v := range e.Usage {
		usage[k] = v
	}
	usage["logical_call_id"] = id
	usage["event_kind"] = "terminal"
	e.Usage = usage
	if e.OperatorRole == "system" {
		e.OperatorID = 0
	}
	return AppendTx(ctx, tx, e)
}
func (s *Store) Observe(ctx context.Context, id string, e Entry) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ObserveTx(ctx, tx, id, e); err != nil {
		return err
	}
	return tx.Commit()
}

func Usage(ctx context.Context) map[string]any {
	if c, ok := ctx.Value(usageKey{}).(*UsageCapture); ok {
		return c.Value()
	}
	return nil
}
