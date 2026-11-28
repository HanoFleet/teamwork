package httpapi

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"campusclaw/internal/auth"
	"campusclaw/internal/config"
)

type validationConnector struct {
	conn *validationConn
}

func (c validationConnector) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }
func (validationConnector) Driver() driver.Driver                          { return anonymousDriver{} }

type validationConn struct {
	anonymousConn
	role       string
	auditReads int
	writes     int
	denied     int
}

func (c *validationConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "FROM sessions"):
		return &validationRows{[]driver.Value{int64(1), "user-fixture", c.role, int64(1), "A", "", time.Now().Add(time.Hour)}}, nil
	case strings.Contains(query, "FROM skills"):
		switch args[0].Value {
		case "grade":
			return &validationRows{[]driver.Value{int64(1), "grade", "Grade", "Fixture", true, time.Now()}}, nil
		case "guide":
			return &validationRows{[]driver.Value{int64(2), "guide", "Guide", "Fixture", false, time.Now()}}, nil
		default:
			return &validationRows{}, nil
		}
	case strings.Contains(query, "FROM audit_logs"):
		c.auditReads++
		return nil, errors.New("fixture audit store unavailable")
	case strings.Contains(query, "FROM submissions"):
		if args[0].Value != int64(42) {
			return &validationRows{}, nil
		}
		now := time.Now()
		return &validationRows{[]driver.Value{int64(42), int64(1), int64(2), int64(1), "fixture", int64(1), "submitted", now, now}}, nil
	default:
		c.calls.Add(1)
		return nil, errors.New("unexpected query")
	}
}

func (c *validationConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if strings.Contains(query, "audit_logs") && len(args) > 8 && args[8].Value == "denied" {
		c.denied++
		return driver.RowsAffected(1), nil
	}
	c.writes++
	return nil, errors.New("unexpected write")
}

type validationRows struct{ values []driver.Value }

func (r *validationRows) Columns() []string { return make([]string, len(r.values)) }
func (*validationRows) Close() error        { return nil }
func (r *validationRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values)
	r.values = nil
	return nil
}

func TestSecurityValidationRejectsWithoutWrites(t *testing.T) {
	signingFixture := strings.Repeat("a", 32)
	bearer, err := auth.IssueJWT(signingFixture, "validation-fixture", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, method, path, body string
		status                   int
		errorCode                string
		auditReads               int
	}{
		{"unknown config field", "PATCH", "/api/skills/grade", `{"unknown":true}`, 400, "invalid_request", 0},
		{"invalid enabled type", "PATCH", "/api/skills/grade", `{"enabled":"true"}`, 400, "invalid_request", 0},
		{"overlong config name", "PATCH", "/api/skills/grade", `{"name":"` + strings.Repeat("a", 256) + `"}`, 400, "invalid_request", 0},
		{"invalid audit limit", "GET", "/api/audit-logs?limit=101", "", 400, "invalid_request", 0},
		{"invalid audit operator", "GET", "/api/audit-logs?operator_id=-1", "", 400, "invalid_request", 0},
		{"invalid audit time", "GET", "/api/audit-logs?from=bad", "", 400, "invalid_request", 0},
		{"audit query unavailable", "GET", "/api/audit-logs", "", 503, "unavailable", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn := &validationConn{role: "teacher", anonymousConn: anonymousConn{calls: new(atomic.Int64)}}
			db := sql.OpenDB(validationConnector{conn})
			t.Cleanup(func() { _ = db.Close() })
			s := New(config.Config{SessionSecret: signingFixture}, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+bearer)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != `{"error":"`+tc.errorCode+`"}` {
				t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.status, tc.errorCode)
			}
			if conn.auditReads != tc.auditReads || conn.denied != 0 || conn.writes != 0 || conn.calls.Load() != 0 {
				t.Fatalf("unexpected storage operations: audit reads=%d writes=%d other=%d", conn.auditReads, conn.writes, conn.calls.Load())
			}
		})
	}
}

// security-hardening / student configuration and unavailable skills.
func TestStudentWritesAndUnavailableSkills(t *testing.T) {
	signingFixture := strings.Repeat("b", 32)
	bearer, err := auth.IssueJWT(signingFixture, "student-fixture", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path, body, response string
		status                       int
	}{
		{"PATCH", "/api/skills/grade", `{"enabled":false}`, "forbidden", 403},
		{"PATCH", "/api/assistants/1", `{"name":"changed"}`, "forbidden", 403},
		{"POST", "/api/skills/unknown/run", `{"submission_id":1}`, "not_found", 404},
		{"POST", "/api/skills/guide/run", `{"submission_id":1}`, "not_found", 404},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			conn := &validationConn{role: "student", anonymousConn: anonymousConn{calls: new(atomic.Int64)}}
			db := sql.OpenDB(validationConnector{conn})
			t.Cleanup(func() { _ = db.Close() })
			s := New(config.Config{SessionSecret: signingFixture}, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+bearer)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != `{"error":"`+tc.response+`"}` {
				t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.status, tc.response)
			}
			if conn.denied != 1 || conn.writes != 0 || conn.calls.Load() != 0 {
				t.Fatalf("want 1 denied audit and no business changes; got %d audit, %d writes, %d other", conn.denied, conn.writes, conn.calls.Load())
			}
		})
	}
}

func TestSameClassPeerCannotEnterGradingTransaction(t *testing.T) {
	signingFixture := strings.Repeat("c", 32)
	bearer, err := auth.IssueJWT(signingFixture, "same-class-peer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	conn := &validationConn{role: "student", anonymousConn: anonymousConn{calls: new(atomic.Int64)}}
	db := sql.OpenDB(validationConnector{conn})
	defer db.Close()
	s := New(config.Config{SessionSecret: signingFixture}, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Exercise only grading storage here. The owned HTTP security run covers
	// the audit-enabled application and counts persisted rows.
	s.audit = nil
	for _, tc := range []struct{ path, body string }{
		{"/api/submissions/42/grade", "{}"},
		{"/api/submissions/999/grade", "{}"},
		{"/api/skills/grade/run", `{"submission_id":42}`},
		{"/api/skills/grade/run", `{"submission_id":999}`},
	} {
		t.Run(tc.path+" "+tc.body, func(t *testing.T) {
			req := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+bearer)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, req)
			if rec.Code != 404 || strings.TrimSpace(rec.Body.String()) != `{"error":"not_found"}` {
				t.Fatalf("want uniform 404, got %d %s", rec.Code, rec.Body.String())
			}
			if conn.writes != 0 || conn.calls.Load() != 0 {
				t.Fatal("denial entered the grading write path")
			}
		})
	}
}

func TestStrictConfigurationDecodingAcceptsIgnoredIdentity(t *testing.T) {
	var assistant assistantPatchRequest
	var skill skillPatchRequest
	for _, dest := range []any{&assistant, &skill} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("PATCH", "/", strings.NewReader(`{"name":"same class","class_id":2,"user_id":9,"role":"student"}`))
		if !decodeStrictJSON(rec, req, dest) {
			t.Fatal("documented ignored identity fields prevent a valid configuration change")
		}
	}
	if assistant.Name == nil || skill.Name == nil || *assistant.Name != "same class" || *skill.Name != "same class" {
		t.Fatal("configuration change was not decoded")
	}
}
