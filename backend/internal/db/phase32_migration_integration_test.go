package db

import (
	"campusclaw/internal/config"
	"context"
	"os"
	"testing"
)

// The caller creates a separate owned database with a legacy result row.
func TestRealPhase32LegacyMigration(t *testing.T) {
	if os.Getenv("PHASE32_MIGRATION") != "1" {
		t.Skip("requires separate owned legacy database")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("configuration", err)
	}
	conn, err := Open(cfg)
	if err != nil {
		t.Fatal("open", err)
	}
	defer conn.Close()
	for i := 0; i < 2; i++ {
		if err = Migrate(context.Background(), conn); err != nil {
			t.Fatal("migration", err)
		}
	}
	var score float64
	var revision, count int
	var source, feedback, nullable string
	err = conn.QueryRow(`SELECT score,score_source,revision,feedback FROM grade_results WHERE submission_id=1 AND version=1`).Scan(&score, &source, &revision, &feedback)
	if err != nil || score != 10 || source != "model" || revision != 1 || feedback != "synthetic legacy" {
		t.Fatal(score, source, revision, feedback, err)
	}
	if err = conn.QueryRow(`SELECT COUNT(*) FROM grade_results`).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if err = conn.QueryRow(`SELECT IS_NULLABLE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='grade_results' AND COLUMN_NAME='task_id'`).Scan(&nullable); err != nil || nullable != "YES" {
		t.Fatal(nullable, err)
	}
}
