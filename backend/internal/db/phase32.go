package db

import (
	"context"
	"database/sql"
	"errors"
)

// migratePhase32 only expands the existing schema. The dedicated connection
// keeps the advisory lock across all statements in concurrent API/worker boots.
func migratePhase32(ctx context.Context, db *sql.DB) error {
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	var acquired int
	if err = lock.QueryRowContext(ctx, `SELECT GET_LOCK(CONCAT(DATABASE(), ':phase32'), 60)`).Scan(&acquired); err != nil {
		return err
	}
	if acquired != 1 {
		return errors.New("phase32 migration lock unavailable")
	}
	defer lock.ExecContext(context.Background(), `SELECT RELEASE_LOCK(CONCAT(DATABASE(), ':phase32'))`)
	if err = ensureColumn(ctx, db, "grade_results", "score_source", "VARCHAR(16) NOT NULL DEFAULT 'model'"); err != nil {
		return err
	}
	if err = ensureColumn(ctx, db, "grade_results", "revision", "INT NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	var nullable string
	if err = lock.QueryRowContext(ctx, `SELECT IS_NULLABLE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='grade_results' AND COLUMN_NAME='task_id'`).Scan(&nullable); err != nil {
		return err
	}
	if nullable == "NO" {
		if _, err = lock.ExecContext(ctx, `ALTER TABLE grade_results MODIFY COLUMN task_id CHAR(26) NULL`); err != nil {
			return err
		}
	}
	_, err = lock.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS assignment_hint_catalogs (
 assignment_id BIGINT PRIMARY KEY,
 problem_key VARCHAR(128) NOT NULL,
 hints_json JSON NOT NULL,
 reviewed_by BIGINT NULL,
 reviewed_at DATETIME NULL,
 content_source VARCHAR(32) NOT NULL,
 created_at DATETIME NOT NULL,
 updated_at DATETIME NOT NULL,
 FOREIGN KEY (assignment_id) REFERENCES assignments(id),
 FOREIGN KEY (reviewed_by) REFERENCES users(id)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}
