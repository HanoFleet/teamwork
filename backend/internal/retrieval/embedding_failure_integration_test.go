package retrieval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"campusclaw/internal/chunk"
	"campusclaw/internal/config"
	"campusclaw/internal/db"
	"campusclaw/internal/embed"
	"campusclaw/internal/qdrant"
)

// knowledge-retrieval / 嵌入失败时原文仍在.
func TestRealEmbeddingFailureAndRecovery(t *testing.T) {
	if os.Getenv("BATCH04_ISOLATED") != "1" {
		t.Skip("requires owned MySQL and Qdrant")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("invalid isolated config")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := db.Open(cfg)
	if err != nil {
		t.Fatal("could not open test MySQL")
	}
	defer conn.Close()
	var teacher, class int64
	if err := conn.QueryRowContext(ctx, "SELECT id,class_id FROM users WHERE username='teacher_a'").Scan(&teacher, &class); err != nil {
		t.Fatal("missing isolated teacher fixture")
	}
	vec := qdrant.New(cfg.QdrantURL, embed.LocalDim)
	if !vec.Available(ctx) {
		t.Fatal("Qdrant must be healthy before injecting embedding failure")
	}
	const marker = "synthetic-private-provider-response"
	for _, mode := range []string{"timeout", "unavailable", "malformed", "wrong_dimension", "partial_batch"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch mode {
				case "timeout":
					_, _ = io.Copy(io.Discard, r.Body)
					select {
					case <-r.Context().Done():
					case <-time.After(2 * time.Second):
					}
				case "unavailable":
					http.Error(w, marker, 503)
				case "malformed":
					_, _ = io.WriteString(w, marker)
				case "wrong_dimension":
					_, _ = io.WriteString(w, `{"data":[{"index":0,"embedding":[0.5]}]}`)
				case "partial_batch":
					_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{
						map[string]any{"index": 0, "embedding": make([]float32, embed.LocalDim)},
					}})
				}
			}))
			defer server.Close()
			body := "单调递增"
			if mode == "partial_batch" {
				body = strings.Repeat("单调递增。", 280)
			}
			res, err := conn.ExecContext(ctx, `INSERT INTO materials
				(class_id,uploader_id,title,storage_name,original_ext,byte_size,created_at)
				VALUES (?,?,'batch04 embedding fixture','batch04-fixture','txt',?,UTC_TIMESTAMP())`, class, teacher, len(body))
			if err != nil {
				t.Fatal("material fixture insert failed")
			}
			mid, _ := res.LastInsertId()
			service := New(conn, embed.NewHTTP(server.URL, marker, "fixture"), vec, nil)
			t.Cleanup(func() {
				cleanup, done := context.WithTimeout(context.Background(), 10*time.Second)
				defer done()
				ids, _ := service.chunkIDs(cleanup, mid)
				if err := vec.Delete(cleanup, ids); err != nil {
					t.Error("Qdrant fixture cleanup failed")
				}
				for _, table := range []string{"knowledge_chunks", "knowledge_entries", "materials"} {
					filter := "material_id"
					if table == "materials" {
						filter = "id"
					}
					if _, err := conn.ExecContext(cleanup, "DELETE FROM "+table+" WHERE "+filter+"=?", mid); err != nil {
						t.Error("MySQL fixture cleanup failed")
					}
				}
			})
			if _, err := conn.ExecContext(ctx, `INSERT INTO knowledge_entries
				(material_id,class_id,body,created_at) VALUES (?,?,?,UTC_TIMESTAMP())`, mid, class, body); err != nil {
				t.Fatal("body fixture insert failed")
			}
			call, stop := context.WithTimeout(ctx, 500*time.Millisecond)
			indexErr := service.IndexMaterial(call, mid, chunk.Options{})
			stop()
			if indexErr == nil || strings.Contains(indexErr.Error(), marker) {
				t.Fatal("expected sanitized provider failure")
			}
			var original string
			var failed, total int
			if err := conn.QueryRowContext(ctx, `SELECT e.body FROM knowledge_entries e JOIN materials m ON m.id=e.material_id
				WHERE e.material_id=?`, mid).Scan(&original); err != nil || original != body {
				t.Fatal("original material was lost")
			}
			if err := conn.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(index_status='failed'),0)
				FROM knowledge_chunks WHERE material_id=?`, mid).Scan(&total, &failed); err != nil || total == 0 || failed != total {
				t.Fatalf("expected all chunks failed, total=%d failed=%d", total, failed)
			}
			if mode == "partial_batch" && total < 2 {
				t.Fatal("batch test needs multiple chunks")
			}
			oldIDs, err := service.chunkIDs(ctx, mid)
			if err != nil || len(oldIDs) != total || !vec.Available(ctx) {
				t.Fatal("failed-state inspection unavailable")
			}
			assertPoints := func(ids []uint64, status int) {
				t.Helper()
				for _, id := range ids {
					checkQdrantPoint(t, cfg.QdrantURL, id, status)
				}
			}
			assertPoints(oldIDs, 404)
			service.embed = embed.Local{}
			if err := service.IndexMaterial(ctx, mid, chunk.Options{}); err != nil {
				t.Fatal("retry with healthy embedding failed")
			}
			newIDs, err := service.chunkIDs(ctx, mid)
			if err != nil || len(newIDs) != total {
				t.Fatal("retry changed chunk count")
			}
			var ready int
			if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM knowledge_chunks WHERE material_id=? AND index_status='ready'", mid).Scan(&ready); err != nil || ready != total {
				t.Fatal("retry did not restore all ready chunks")
			}
			assertPoints(oldIDs, 404)
			assertPoints(newIDs, 200)
			if err := conn.QueryRowContext(ctx, "SELECT body FROM knowledge_entries WHERE material_id=?", mid).Scan(&original); err != nil || original != body {
				t.Fatal("retry changed original body")
			}
			t.Logf("failure=%s mysql_failed=%d old_points=0 retry_ready=%d new_points=%d", mode, failed, ready, len(newIDs))
		})
	}
}

func checkQdrantPoint(t *testing.T, origin string, id uint64, status int) {
	t.Helper()
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(fmt.Sprintf("%s/collections/%s/points/%d", strings.TrimRight(origin, "/"), qdrant.Collection, id))
	if err != nil {
		t.Fatal("Qdrant point inspection failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		t.Fatalf("Qdrant point %d got %d, wanted %d", id, resp.StatusCode, status)
	}
}
