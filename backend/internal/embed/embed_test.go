package embed

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGatewayFailuresDoNotExposeResponseOrAcceptInvalidVectors(t *testing.T) {
	marker := "synthetic-gateway-private-marker"
	full := make([]float32, LocalDim)
	for _, tc := range []struct {
		name   string
		status int
		rows   []map[string]any
	}{
		{"gateway error", 503, nil},
		{"invalid dimension", 200, []map[string]any{{"index": 0, "embedding": []float32{1}}}},
		{"partial batch", 200, []map[string]any{{"index": 0, "embedding": full}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				if tc.rows == nil {
					_, _ = w.Write([]byte(marker))
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": tc.rows})
			}))
			defer server.Close()
			texts := []string{"fixture"}
			if tc.name == "partial batch" {
				texts = append(texts, "second fixture")
			}
			vectors, err := NewHTTP(server.URL, marker, "synthetic").Embed(context.Background(), texts)
			if vectors != nil || err == nil || strings.Contains(err.Error(), marker) {
				t.Fatal("expected a sanitized, all-or-nothing embedding failure")
			}
		})
	}
}
