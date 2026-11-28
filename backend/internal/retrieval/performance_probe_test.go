package retrieval

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"campusclaw/internal/config"
	"campusclaw/internal/db"
	"campusclaw/internal/embed"
	"campusclaw/internal/qdrant"
)

type componentSample struct {
	KeywordMS   float64 `json:"mysql_keyword_ms"`
	ReadyMS     float64 `json:"qdrant_ready_ms"`
	EmbeddingMS float64 `json:"embedding_ms"`
	SearchMS    float64 `json:"qdrant_search_ms"`
	HydrateMS   float64 `json:"mysql_hydrate_ms"`
}

// TestLocalSearchComponentTiming samples the same retrieval primitives against
// an existing synthetic fixture. These serial timings are separate from HTTP load.
func TestLocalSearchComponentTiming(t *testing.T) {
	query := os.Getenv("BENCH_COMPONENT_QUERY")
	if query == "" {
		t.Skip("requires the isolated performance fixture")
	}
	cfg, err := config.Load()
	if err != nil || !strings.HasPrefix(cfg.EmbeddingURL, "local") {
		t.Fatal("requires a valid fixture with local embedding")
	}
	classID, err := strconv.ParseInt(os.Getenv("BENCH_COMPONENT_CLASS"), 10, 64)
	if err != nil || classID < 1 {
		t.Fatal("requires the authorized fixture class ID")
	}
	conn, err := db.Open(cfg)
	if err != nil {
		t.Fatal("fixture MySQL connection could not be opened")
	}
	defer conn.Close()
	embedding := embed.New(cfg.EmbeddingURL, cfg.EmbeddingAPIKey, cfg.EmbeddingModel)
	vectors := qdrant.New(cfg.QdrantURL, embedding.Dim())
	service := New(conn, embedding, vectors, nil)
	samples := make([]componentSample, 0, 20)
	for i := 0; i < 23; i++ {
		s := measureComponents(t, service, classID, query)
		if i >= 3 {
			samples = append(samples, s)
		}
	}
	result, err := json.Marshal(samples)
	if err != nil {
		t.Fatal("could not serialize measurements")
	}
	fmt.Printf("COMPONENT_SAMPLES %s\n", result)
}

func measureComponents(t *testing.T, s *Service, classID int64, query string) (result componentSample) {
	t.Helper()
	ms := func(start time.Time) float64 { return float64(time.Since(start)) / float64(time.Millisecond) }
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	keyword, err := s.keyword(ctx, classID, query, 8)
	result.KeywordMS = ms(start)
	if err != nil || len(keyword) == 0 {
		t.Fatal("expected fixture keyword hits")
	}
	start = time.Now()
	ready := s.qdrant.Available(ctx)
	result.ReadyMS = ms(start)
	if !ready {
		t.Fatal("fixture Qdrant unavailable")
	}
	start = time.Now()
	embedding, err := s.embed.Embed(ctx, []string{query})
	result.EmbeddingMS = ms(start)
	if err != nil || len(embedding) != 1 {
		t.Fatal("expected a local query vector")
	}
	start = time.Now()
	matches, err := s.qdrant.Search(ctx, embedding[0], classID, 8)
	result.SearchMS = ms(start)
	if err != nil || len(matches) == 0 {
		t.Fatal("expected fixture vector hits")
	}
	ids := make([]int64, 0, len(matches))
	for _, match := range matches {
		ids = append(ids, int64(match.ID))
	}
	start = time.Now()
	hydrated, err := s.loadHits(ctx, classID, ids)
	result.HydrateMS = ms(start)
	if err != nil || len(hydrated) != len(ids) {
		t.Fatal("fixture Qdrant results must hydrate from their MySQL class")
	}
	return result
}
