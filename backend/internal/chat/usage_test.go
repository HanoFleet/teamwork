package chat

import (
	"campusclaw/internal/audit"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// skill-observability/真实用量与脱敏/远端用量: parse the actual protocol reply.
func TestRemoteUsageCapture(t *testing.T) {
	for _, usage := range []string{`,"usage":{"prompt_tokens":7,"completion_tokens":3,"total_tokens":10,"prompt":"omit"}`, ""} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[{"message":{"content":"reviewed hint"}}]}`[:len(`{"choices":[{"message":{"content":"reviewed hint"}}]}`)-1]+usage+`}`)
		}))
		ctx, c := audit.Capture(context.Background(), false)
		_, err := NewHTTP(srv.URL, "synthetic", "configured-model").Complete(ctx, "synthetic", nil, nil)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		v := c.Value()
		if usage == "" {
			if v["usage_status"] != "unknown" {
				t.Fatal(v)
			}
		} else if v["total_tokens"] != int64(10) || v["prompt"] != nil || v["model"] != "configured-model" {
			t.Fatal(v)
		}
	}
}
