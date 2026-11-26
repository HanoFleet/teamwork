package audit

import (
	"context"
	"sync"
	"testing"
)

// skill-observability/真实用量与脱敏: per-call captures cannot contaminate peers.
func TestUsageIsolationAndWhitelist(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx, c := Capture(context.Background(), false)
			RecordUsage(ctx, "reviewed-model", map[string]any{"total_tokens": float64(n), "prompt": "secret", "cost": 12.0})
			v := c.Value()
			if v["total_tokens"] != int64(n) || v["prompt"] != nil || v["cost"] != nil {
				t.Errorf("bad capture: %v", v)
			}
		}(i)
	}
	wg.Wait()
	_, c := Capture(context.Background(), true)
	if c.Value()["usage_status"] != "not_applicable" {
		t.Fatal("local usage")
	}
	ctx, c := Capture(context.Background(), false)
	RecordUsage(ctx, "model", map[string]any{"total_tokens": -1.0})
	if c.Value()["usage_status"] != "unknown" || c.Value()["total_tokens"] != nil {
		t.Fatal("invented usage")
	}
}
