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
	queries, filters int
	modelCalls       int64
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
	return r, nil
}

type isolationChat struct{ s *isolationState }

func (c isolationChat) Calls() int64 { return c.s.modelCalls }
func (c isolationChat) Complete(context.Context, string, []chat.Message, []string) (string, error) {
	c.s.modelCalls++
	return "should not run", nil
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
				Filter struct {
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
