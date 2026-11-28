package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"campusclaw/internal/config"
)

func TestPublicRouteRejections(t *testing.T) {
	for _, tc := range []struct {
		method string
		path   string
		status int
		body   string
	}{
		{http.MethodGet, "/health?x=1", 400, `{"error":"invalid_request"}`},
		{http.MethodPost, "/health", 405, "Method Not Allowed"},
		{http.MethodGet, "/api/not-registered", 404, "404 page not found"},
		{http.MethodGet, "/uploads/guessed.txt", 404, "404 page not found"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			s := New(config.Config{}, nil, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)))
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.body {
				t.Fatalf("got status %d and body %q, want %d and %q", rec.Code, rec.Body.String(), tc.status, tc.body)
			}
		})
	}
}

func TestHealthRejectionOmitsRequestSecrets(t *testing.T) {
	var logs bytes.Buffer
	s := New(config.Config{}, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	query := url.Values{"token": {"query-fixture"}}
	req := httptest.NewRequest(http.MethodGet, "/health?"+query.Encode(), nil)
	req.Header.Set("Authorization", "Bearer bearer-fixture")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "cookie-fixture"})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("want one JSON log entry: %v", err)
	}
	if entry["path"] != "/health" || rec.Code != http.StatusBadRequest ||
		strings.TrimSpace(rec.Body.String()) != `{"error":"invalid_request"}` {
		t.Fatal("health rejection did not preserve the expected log path and response")
	}
	observed := strings.ToLower(logs.String() + rec.Body.String())
	for _, marker := range []string{req.URL.RawQuery, query.Get("token"), "authorization", "bearer-fixture", "cookie", "password"} {
		if strings.Contains(observed, marker) {
			t.Errorf("log or response contains forbidden marker %q", marker)
		}
	}
}
