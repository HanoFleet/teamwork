package qdrant

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// The production collection name is fixed. This test-only transport scopes all
// actual client requests to a unique collection on a real isolated Qdrant server.
type scopedTransport struct {
	name string
	fail bool
}

func (s *scopedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	u := *r.URL
	clone.URL = &u
	clone.URL.Path = strings.Replace(clone.URL.Path, "/collections/"+Collection, "/collections/"+s.name, 1)
	if s.fail {
		clone.URL.Host = "127.0.0.1:1"
	}
	return http.DefaultTransport.RoundTrip(clone)
}

func TestRealQdrantLifecycle(t *testing.T) {
	base := os.Getenv("QDRANT_TEST_URL")
	if base == "" {
		t.Skip("QDRANT_TEST_URL required for real integration")
	}
	ctx := context.Background()
	name := fmt.Sprintf("phase312_%d", time.Now().UnixNano())
	sentinel := name + "_sentinel"
	c := New(base, 2)
	transport := &scopedTransport{name: name}
	c.http.Transport = transport
	raw := func(method, path string, p any) int {
		status, _, err := New(base, 2).do(ctx, method, path, p)
		if err != nil {
			t.Fatal(err)
		}
		return status
	}
	if raw("PUT", "/collections/"+sentinel, map[string]any{"vectors": map[string]any{"size": 2, "distance": "Cosine"}}) >= 300 {
		t.Fatal("sentinel create")
	}
	defer func() {
		if raw("DELETE", "/collections/"+sentinel, nil) >= 300 {
			t.Error("sentinel cleanup")
		}
	}()
	defer func() {
		if !strings.HasPrefix(name, "phase312_") {
			t.Fatal("unsafe cleanup")
		}
		if raw("DELETE", "/collections/"+name, nil) >= 300 {
			t.Error("owned collection cleanup")
		}
		if raw("GET", "/collections/"+sentinel, nil) != 200 {
			t.Error("cleanup damaged other collection")
		}
	}()
	t.Run("collection_create_read", func(t *testing.T) {
		if err := c.EnsureCollection(ctx); err != nil {
			t.Fatal(err)
		}
		if !c.Available(ctx) {
			t.Fatal("unavailable")
		}
	})
	points := []Point{{ID: 1, Vector: []float32{1, 0}, Payload: map[string]any{"class_id": 1, "marker": "alpha"}}, {ID: 2, Vector: []float32{1, 0}, Payload: map[string]any{"class_id": 2, "marker": "beta"}}}
	t.Run("write_vectors", func(t *testing.T) {
		if err := c.Upsert(ctx, points); err != nil {
			t.Fatal(err)
		}
	})
	for _, id := range []int64{1, 2, 99} {
		id := id
		t.Run(fmt.Sprintf("class_filter_%d", id), func(t *testing.T) {
			hits, err := c.Search(ctx, []float32{1, 0}, id, 8)
			if err != nil {
				t.Fatal(err)
			}
			want := 1
			if id == 99 {
				want = 0
			}
			if len(hits) != want {
				t.Fatalf("got %d want %d", len(hits), want)
			}
			for _, h := range hits {
				if int64(h.Payload["class_id"].(float64)) != id {
					t.Fatal("cross-class leak")
				}
			}
		})
	}
	t.Run("repeat_upsert_update_metadata", func(t *testing.T) {
		points[0].Payload["marker"] = "updated"
		for i := 0; i < 2; i++ {
			if err := c.Upsert(ctx, points[:1]); err != nil {
				t.Fatal(err)
			}
		}
		hits, err := c.Search(ctx, []float32{1, 0}, 1, 8)
		if err != nil || len(hits) != 1 || hits[0].Payload["marker"] != "updated" {
			t.Fatalf("%v %v", hits, err)
		}
	})
	t.Run("connection_failure_recovery", func(t *testing.T) {
		transport.fail = true
		if c.Available(ctx) {
			t.Fatal("closed connection available")
		}
		if _, err := c.Search(ctx, []float32{1, 0}, 1, 8); err == nil {
			t.Fatal("failure hidden")
		}
		transport.fail = false
		if !c.Available(ctx) {
			t.Fatal("recovery failed")
		}
		if _, err := c.Search(ctx, []float32{1, 0}, 1, 8); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("delete_and_absent", func(t *testing.T) {
		if err := c.Delete(ctx, []uint64{1, 999}); err != nil {
			t.Fatal(err)
		}
		hits, err := c.Search(ctx, []float32{1, 0}, 1, 8)
		if err != nil || len(hits) != 0 {
			t.Fatalf("%v %v", hits, err)
		}
	})
}
