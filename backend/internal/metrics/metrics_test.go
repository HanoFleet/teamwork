package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// skill-observability/低基数与内部采集: deny before attempting a database read.
func TestDenyCollection(t *testing.T) {
	c := &Collector{Token: strings.Repeat("x", 32)}
	for _, token := range []string{"", "Bearer wrong"} {
		r := httptest.NewRequest("GET", "/metrics", nil)
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		c.ServeHTTP(w, r)
		if w.Code != 401 || w.Body.Len() != 0 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	r := httptest.NewRequest("POST", "/metrics", nil)
	w := httptest.NewRecorder()
	c.ServeHTTP(w, r)
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
func TestRoutesUseRegisteredPattern(t *testing.T) {
	c := &Collector{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	for _, path := range []string{"/items/private-user", "/items/other-user", "/unknown-secret"} {
		c.Middleware(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	if len(c.hist) != 2 || c.hist["GET /items/{id}"].Count != 2 || c.hist["unmatched"].Count != 1 {
		t.Fatal("raw path label", c.hist)
	}
}
