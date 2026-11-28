package db

import (
	"campusclaw/internal/config"
	"context"
	"database/sql"
	"errors"
	"maps"
	"os"
	"testing"
	"time"
)

func TestRealIdlePoolKeepsTenConnections(t *testing.T) {
	if os.Getenv("PHASE36_DB_POOL_TEST") != "1" {
		t.Skip("requires an isolated synthetic MySQL")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	pool, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	acquireAndRelease := func() map[int64]bool {
		t.Helper()
		var connections []*sql.Conn
		defer func() {
			for _, conn := range connections {
				if err := conn.Close(); err != nil {
					t.Error(err)
				}
			}
		}()
		ids := make(map[int64]bool, 10)
		for range 10 {
			conn, err := pool.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			connections = append(connections, conn)
			var id int64
			if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids[id] = true
		}
		wait, stop := context.WithTimeout(ctx, 100*time.Millisecond)
		defer stop()
		extra, err := pool.Conn(wait)
		if err == nil {
			extra.Close()
			t.Fatal("pool granted an eleventh connection")
		}
		if !errors.Is(err, context.DeadlineExceeded) || pool.Stats().InUse != 10 {
			t.Fatalf("saturated pool: acquire error %v, stats %+v", err, pool.Stats())
		}
		return ids
	}
	first := acquireAndRelease()
	second := acquireAndRelease()
	stats := pool.Stats()
	if len(first) != 10 || !maps.Equal(first, second) || stats.MaxOpenConnections != 10 || stats.Idle != 10 || stats.MaxIdleClosed != 0 {
		t.Fatalf("first connections: %d; retained connections: %d; idle: %d; idle-limit closures: %d", len(first), len(second), stats.Idle, stats.MaxIdleClosed)
	}
	t.Logf("reused %d distinct connections; idle=%d; blocked acquisitions=%d", len(second), stats.Idle, stats.WaitCount)

	if _, err := pool.ExecContext(ctx, "SELECT no_such_batch05_column"); err == nil {
		t.Fatal("expected MySQL query error")
	}
	wait, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	if _, err := pool.ExecContext(wait, "SELECT SLEEP(2)"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected query cancellation, got %v", err)
	}
	results := make(chan error, 20)
	for range cap(results) {
		go func() {
			var value int
			err := pool.QueryRowContext(ctx, "SELECT 1").Scan(&value)
			if err == nil && value != 1 {
				err = errors.New("unexpected query result")
			}
			results <- err
		}()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	stats = pool.Stats()
	if stats.InUse != 0 || stats.OpenConnections != stats.Idle || stats.OpenConnections > 10 {
		t.Fatalf("connections still in use or beyond cap: %+v", stats)
	}
	t.Logf("20 queries completed after SQL error and cancellation; open=%d idle=%d in use=%d",
		stats.OpenConnections, stats.Idle, stats.InUse)
}
