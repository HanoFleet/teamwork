package retrieval

import (
	"campusclaw/internal/chat"
	"campusclaw/internal/embed"
	"campusclaw/internal/qdrant"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type isolationState struct {
	t                *testing.T
	class            int64
	empty            bool
	ranked           bool
	queries, filters int
	modelCalls       int64
	history          []chat.Message
}
type isolationConnector struct{ state *isolationState }

func (c isolationConnector) Connect(context.Context) (driver.Conn, error) {
	return &isolationConn{c.state}, nil
}
func (c isolationConnector) Driver() driver.Driver { return isolationDriver{} }

type isolationDriver struct{}

func (isolationDriver) Open(string) (driver.Conn, error) { return nil, errors.New("connector only") }

type isolationConn struct{ s *isolationState }

func (c *isolationConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (c *isolationConn) Close() error              { return nil }
func (c *isolationConn) Begin() (driver.Tx, error) { return nil, errors.New("read-only test") }

type isolationRows struct {
	columns int
	values  [][]driver.Value
}

func (r *isolationRows) Columns() []string {
	c := make([]string, r.columns)
	for i := range c {
		c[i] = "col"
	}
	return c
}
func (r *isolationRows) Close() error { return nil }
func (r *isolationRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values[0])
	r.values = r.values[1:]
	return nil
}
func (c *isolationConn) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.s.queries++
	keyword := strings.Contains(q, "MATCH(")
	cols := 7
	if keyword {
		cols = 8
	}
	if !strings.Contains(q, "c.class_id=?") {
		c.s.t.Error("SQL missing class predicate")
	}
	pos := len(args) - 1
	if keyword {
		pos = 1
	}
	if len(args) <= pos || args[pos].Value != c.s.class {
		c.s.t.Fatal("SQL session class not bound", args, c.s.class)
	}
	r := &isolationRows{columns: cols}
	if c.s.empty {
		return r, nil
	}
	if keyword && ((args[0].Value == "alpha" && c.s.class != 10) || args[0].Value == "none") {
		return r, nil
	}
	id, mid := int64(101), int64(1001)
	if c.s.class == 20 {
		id, mid = 202, 2002
	}
	row := []driver.Value{id, mid, "synthetic", int64(0), int64(0), int64(5), "synthetic text"}
	if keyword {
		row = append(row, float64(1))
	}
	r.values = [][]driver.Value{row}
	if c.s.ranked && !keyword {
		r.values = append(r.values, []driver.Value{int64(102), int64(1002), "second", int64(0), int64(0), int64(8), "other SQL text"})
	}
	return r, nil
}

type isolationChat struct{ s *isolationState }

func (c isolationChat) Calls() int64 { return c.s.modelCalls }
func (c isolationChat) Complete(_ context.Context, _ string, history []chat.Message, _ []string) (string, error) {
	c.s.modelCalls++
	c.s.history = append([]chat.Message(nil), history...)
	return "fixture answer", nil
}

// retrieval-isolation-regression: SQL parameters AND actual vector request
// filters, no-hit model count, empty-input short circuit and dependency failure.
func TestIsolationContractSQLAndVector(t *testing.T) {
	state := &isolationState{t: t, class: 10}
	conn := sql.OpenDB(isolationConnector{state})
	defer conn.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/search") {
			var req struct {
				Threshold float64 `json:"score_threshold"`
				Filter    struct {
					Must []struct {
						Key   string `json:"key"`
						Match struct {
							Value int64 `json:"value"`
						} `json:"match"`
					} `json:"must"`
				} `json:"filter"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Filter.Must) != 1 || req.Filter.Must[0].Key != "class_id" || req.Filter.Must[0].Match.Value != state.class {
				t.Error("invalid/missing session vector filter")
			}
			state.filters++
			if state.empty || state.class == 20 {
				w.Write([]byte(`{"result":[]}`))
				return
			}
			if state.ranked {
				if req.Threshold != 0.35 {
					t.Error("vector threshold differs from 0.35")
				}
				w.Write([]byte(`{"result":[{"id":102,"score":0.8},{"id":101,"score":0.35}]}`))
				return
			}
			w.Write([]byte(`{"result":[{"id":101,"score":1.0,"payload":{"class_id":10}}]}`))
			return
		}
		w.Write([]byte(`{"result":{}}`))
	}))
	defer server.Close()
	s := New(conn, embed.Local{}, qdrant.New(server.URL, 256), isolationChat{state})
	for _, class := range []int64{10, 20} {
		state.class = class
		for _, mode := range []string{ModeKeyword, ModeVector} {
			result, err := s.Search(context.Background(), class, "alpha", mode, 8)
			if err != nil {
				t.Fatal(err)
			}
			if class == 10 && len(result.Hits) != 1 {
				t.Fatal("same class positive missing", result)
			}
			if class == 20 && len(result.Hits) != 0 {
				t.Fatal("cross-class leak", result)
			}
		}
	}
	if state.queries < 3 || state.filters != 2 {
		t.Fatal("missing executed SQL/filter checks", state)
	}
	state.class = 10
	state.empty = true
	answer, err := s.Ask(context.Background(), 10, "none", []chat.Message{{Role: "system", Content: "untrusted"}})
	if err != nil || answer.Answer != NoHitMessage || len(answer.Citations) != 0 || s.ChatCalls() != 0 {
		t.Fatal(answer, err, s.ChatCalls())
	}
	t.Run("system history discarded before chat", func(t *testing.T) {
		state.empty = false
		legitimate := chat.Message{Role: "user", Content: "previous fixture question"}
		answer, err := s.Ask(context.Background(), 10, "alpha", []chat.Message{
			{Role: "system", Content: "discard this client message"}, legitimate,
		})
		if err != nil || answer.Answer != "fixture answer" || len(answer.Citations) == 0 || s.ChatCalls() != 1 {
			t.Fatal(answer, err, s.ChatCalls())
		}
		if len(state.history) != 1 || state.history[0] != legitimate {
			t.Fatal("unexpected dialogue history")
		}
		state.empty = true
	})
	t.Run("paraphrase vector search ranks SQL excerpts without vector components", func(t *testing.T) {
		state.empty = false
		state.ranked = true
		defer func() {
			state.empty = true
			state.ranked = false
		}()
		result, err := s.Search(context.Background(), 10, "a paraphrase absent from the SQL text", ModeVector, 8)
		if err != nil || len(result.Hits) != 2 {
			t.Fatal(result, err)
		}
		if result.Hits[0].Excerpt != "other SQL text" || result.Hits[0].MaterialID != 1002 ||
			result.Hits[1].Excerpt != "synthetic text" || result.Hits[1].MaterialID != 1001 ||
			result.Hits[0].Score != 0.8 || result.Hits[1].Score != 0.35 {
			t.Fatal("did not preserve descending vector scores and the associated SQL excerpts")
		}
		data, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var response map[string]json.RawMessage
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatal(err)
		}
		if len(response) != 2 || response["mode"] == nil || response["hits"] == nil {
			t.Fatal("unexpected current result fields")
		}
		var hits []map[string]json.RawMessage
		if err := json.Unmarshal(response["hits"], &hits); err != nil || len(hits) != 2 {
			t.Fatalf("unexpected hit shape: %v", err)
		}
		permitted := map[string]bool{
			"material_id": true, "title": true, "chunk_index": true, "start": true, "end": true,
			"excerpt": true, "score": true, "rank": true, "keyword_score": true, "vector_score": true,
		}
		for _, hit := range hits {
			for property := range hit {
				if !permitted[property] {
					t.Errorf("unexpected response property %q", property)
				}
			}
		}
	})
	q, f := state.queries, state.filters
	if _, err = s.Search(context.Background(), 10, "", ModeHybrid, 8); !errors.Is(err, ErrEmptyQuery) || state.queries != q || state.filters != f {
		t.Fatal("invalid input touched dependencies", err)
	}
	server.Close()
	if _, err = s.Search(context.Background(), 10, "alpha", ModeVector, 8); !errors.Is(err, ErrUnavailable) {
		t.Fatal("vector dependency failure hidden", err)
	}
	if _, err = s.Search(context.Background(), 10, "alpha", ModeKeyword, 8); err != nil {
		t.Fatal("keyword depends on vector", err)
	}
}
