package db

import (
	"context"
	"database/sql"
)

// Additive bootstrap migration; existing schema definitions are unchanged.
func migrateCSRF(ctx context.Context, conn *sql.DB) error {
	_, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS csrf_nonces (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 nonce_hash CHAR(64) NOT NULL UNIQUE,
 session_id CHAR(64) NOT NULL,
 method VARCHAR(8) NOT NULL,
 resource_path VARCHAR(255) NOT NULL,
 expires_at DATETIME(6) NOT NULL,
 consumed_at DATETIME(6) NULL,
 created_at DATETIME(6) NOT NULL,
 updated_at DATETIME(6) NOT NULL,
 INDEX idx_csrf_session_expiry (session_id,expires_at),
 CONSTRAINT fk_csrf_session FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}
