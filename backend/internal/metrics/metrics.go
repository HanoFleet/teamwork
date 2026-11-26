// Package metrics exposes only low-cardinality, persisted terminal facts.
package metrics

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type Collector struct {
	DB                                           *sql.DB
	Token, BrokerURL, BrokerUser, BrokerPassword string
	mu                                           sync.Mutex
	hist                                         map[string]*histogram
	last                                         time.Time
	ready, unacked                               float64
}
type histogram struct {
	Count   int
	Sum     float64
	Buckets [8]int
}

var bounds = []float64{.005, .01, .025, .05, .1, .5, 2, 10}

func (c *Collector) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		// ServeMux assigns the registered pattern, never a raw resource path.
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.hist == nil {
			c.hist = map[string]*histogram{}
		}
		h := c.hist[route]
		if h == nil {
			h = &histogram{}
			c.hist[route] = h
		}
		v := time.Since(start).Seconds()
		h.Count++
		h.Sum += v
		for i, b := range bounds {
			if v <= b {
				h.Buckets[i]++
			}
		}
	})
}
func (c *Collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/metrics" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	if c.Token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+c.Token)) != 1 {
		w.WriteHeader(401)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	rows, err := c.DB.QueryContext(ctx, `SELECT skill_key,result_status,COUNT(*) FROM skill_observations GROUP BY skill_key,result_status`)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer rows.Close()
	text := "# TYPE campusclaw_skill_calls_total counter\n"
	counts := map[string]int64{}
	for rows.Next() {
		var skill, status string
		var n int64
		if rows.Scan(&skill, &status, &n) != nil {
			w.WriteHeader(503)
			return
		}
		if (skill == "grade" || skill == "guide" || skill == "explain") && (status == "success" || status == "failure" || status == "denied") {
			counts[skill+":"+status] = n
		}
	}
	if rows.Err() != nil {
		w.WriteHeader(503)
		return
	}
	for _, skill := range []string{"grade", "guide", "explain"} {
		for _, status := range []string{"success", "failure", "denied"} {
			text += fmt.Sprintf("campusclaw_skill_calls_total{skill=%q,status=%q} %d\n", skill, status, counts[skill+":"+status])
		}
	}
	brokerOK := false
	if c.BrokerURL != "" {
		req, err := http.NewRequestWithContext(ctx, "GET", c.BrokerURL+"/api/queues", nil)
		if err == nil {
			req.SetBasicAuth(c.BrokerUser, c.BrokerPassword)
			resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
			if err == nil {
				defer resp.Body.Close()
				var q []struct {
					Ready   float64 `json:"messages_ready"`
					Unacked float64 `json:"messages_unacknowledged"`
				}
				if resp.StatusCode == 200 && json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&q) == nil {
					var ready, unacked float64
					for _, v := range q {
						ready += v.Ready
						unacked += v.Unacked
					}
					c.mu.Lock()
					c.ready = ready
					c.unacked = unacked
					c.last = time.Now()
					c.mu.Unlock()
					brokerOK = true
				}
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	for route, h := range c.hist {
		for i, b := range bounds {
			text += fmt.Sprintf("campusclaw_http_request_duration_seconds_bucket{route=%q,le=%q} %d\n", route, fmt.Sprint(b), h.Buckets[i])
		}
		text += fmt.Sprintf("campusclaw_http_request_duration_seconds_bucket{route=%q,le=\"+Inf\"} %d\ncampusclaw_http_request_duration_seconds_count{route=%q} %d\ncampusclaw_http_request_duration_seconds_sum{route=%q} %g\n", route, h.Count, route, h.Count, route, h.Sum)
	}
	up := 0
	if brokerOK {
		up = 1
		text += fmt.Sprintf("campusclaw_broker_ready %g\ncampusclaw_broker_unacked %g\n", c.ready, c.unacked)
	}
	text += fmt.Sprintf("campusclaw_broker_up %d\n", up)
	if !c.last.IsZero() {
		text += fmt.Sprintf("campusclaw_broker_last_success_timestamp_seconds %d\n", c.last.Unix())
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprint(w, text)
}
