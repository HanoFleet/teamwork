package httpapi

import (
	"campusclaw/internal/config"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type anonymousConnector struct{ calls *atomic.Int64 }

func (c anonymousConnector) Connect(context.Context) (driver.Conn, error) {
	return anonymousConn{c.calls}, nil
}
func (c anonymousConnector) Driver() driver.Driver { return anonymousDriver{} }

// Authentication deliberately checks DB readiness before returning anonymous
// 401. A successful Ping is not a business SQL retrieval operation.
type anonymousConn struct{ calls *atomic.Int64 }

func (c anonymousConn) Ping(context.Context) error { return nil }
func (c anonymousConn) Close() error               { return nil }
func (c anonymousConn) Begin() (driver.Tx, error) {
	c.calls.Add(1)
	return nil, errors.New("unexpected transaction")
}
func (c anonymousConn) Prepare(string) (driver.Stmt, error) {
	c.calls.Add(1)
	return nil, errors.New("unexpected SQL")
}
func (c anonymousConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	c.calls.Add(1)
	return nil, errors.New("unexpected business query")
}

type anonymousDriver struct{}

func (anonymousDriver) Open(string) (driver.Conn, error) { return nil, errors.New("connector only") }

func TestPhase32AnonymousNeverReachesDependencies(t *testing.T) {
	var sqlCalls, vectorCalls atomic.Int64
	db := sql.OpenDB(anonymousConnector{&sqlCalls})
	defer db.Close()
	vector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { vectorCalls.Add(1); w.WriteHeader(500) }))
	defer vector.Close()
	s := New(config.Config{EmbeddingURL: "local", ChatURL: "local", QdrantURL: vector.URL}, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, tc := range []struct{ method, path string }{{"POST", "/api/search"}, {"POST", "/api/skills/guide/run"}, {"POST", "/api/skills/explain/run"}, {"PATCH", "/api/submissions/1/grade-result"}, {"GET", "/api/submissions/1/grade-result"}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"query":"alpha"}`))
		req.Header.Set("Content-Type", "application/json")
		s.Handler().ServeHTTP(w, req)
		if w.Code != 401 {
			t.Fatal(tc, w.Code, w.Body.String())
		}
	}
	if sqlCalls.Load() != 0 || vectorCalls.Load() != 0 {
		t.Fatal("anonymous request reached SQL/vector", sqlCalls.Load(), vectorCalls.Load())
	}
}
