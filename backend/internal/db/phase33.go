package db

import (
	"context"
	"database/sql"
)

// Additive and idempotent. Rollback is application rollback; retain facts.
func migratePhase33(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS skill_observations (
 logical_call_id VARCHAR(64) NOT NULL,
 event_kind VARCHAR(16) NOT NULL,
 skill_key VARCHAR(16) NOT NULL,
 result_status VARCHAR(16) NOT NULL,
 duration_ms BIGINT NULL,
 created_at DATETIME(6) NOT NULL,
 PRIMARY KEY(logical_call_id,event_kind),
 INDEX idx_observation_skill_status(skill_key,result_status),
 INDEX idx_observation_time(created_at)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}
