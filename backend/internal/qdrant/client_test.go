package qdrant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchClassFilterAndMalformedResponse(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			_, _ = w.Write([]byte(`{"result":true}`))
			return
		}
		calls++
		var v struct {
			Limit  int `json:"limit"`
			Filter struct {
				Must []struct {
					Key   string `json:"key"`
					Match struct {
						Value int64 `json:"value"`
					} `json:"match"`
				} `json:"must"`
			} `json:"filter"`
		}
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			t.Error(err)
		}
		if v.Limit != 8 || len(v.Filter.Must) != 1 || v.Filter.Must[0].Key != "class_id" || v.Filter.Must[0].Match.Value != 12 {
			t.Errorf("incorrect class filter: %+v", v)
		}
		if calls == 2 {
			_, _ = w.Write([]byte(`not-json`))
			return
		}
		_, _ = w.Write([]byte(`{"result":[{"id":1,"score":0.9,"payload":{"class_id":12}},{"id":2,"score":0.1,"payload":{}}]}`))
	}))
	defer srv.Close()
	c := New(srv.URL, 2)
	hits, err := c.Search(context.Background(), []float32{1, 0}, 12, 0)
	if err != nil || len(hits) != 1 || hits[0].ID != 1 {
		t.Fatalf("hits=%v err=%v", hits, err)
	}
	if _, err = c.Search(context.Background(), []float32{1, 0}, 12, 0); err == nil {
		t.Fatal("malformed response accepted")
	}
}

func TestClientFailuresAndEmptyWrites(t *testing.T) {
	ctx := context.Background()
	c := New("http://127.0.0.1:1", 2)
	if c.Available(ctx) {
		t.Fatal("closed port available")
	}
	if err := c.EnsureCollection(ctx); err == nil {
		t.Fatal("connection failure hidden")
	}
	if err := c.Upsert(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, nil); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && r.URL.Path == "/collections/"+Collection {
			w.WriteHeader(200)
			return
		}
		w.WriteHeader(503)
	}))
	defer srv.Close()
	c = New(srv.URL, 2)
	if _, err := c.Search(ctx, []float32{1, 0}, 1, 1); err == nil {
		t.Fatal("search 503 hidden")
	}
	if err := c.Delete(ctx, []uint64{1}); err == nil {
		t.Fatal("delete 503 hidden")
	}
	if err := c.Upsert(ctx, []Point{{ID: 1, Vector: []float32{1, 0}}}); err == nil {
		t.Fatal("upsert 503 hidden")
	}
}
