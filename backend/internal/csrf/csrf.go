// Package csrf owns one-use configuration-write credentials, never raw storage.
package csrf

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"campusclaw/internal/auth"
)

var ErrInvalid = errors.New("csrf_invalid")
var ErrLimit = errors.New("rate_limited")

func Digest(raw string) (string, error) {
	if len(raw) != 64 {
		return "", ErrInvalid
	}
	if _, err := hex.DecodeString(raw); err != nil {
		return "", ErrInvalid
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:]), nil
}

func lockSession(ctx context.Context, tx *sql.Tx, id string) error {
	var found string
	err := tx.QueryRowContext(ctx, `SELECT id FROM sessions WHERE id=? AND expires_at>UTC_TIMESTAMP() FOR UPDATE`, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalid
	}
	return err
}

func Issue(ctx context.Context, db *sql.DB, session, method, path string) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err = lockSession(ctx, tx, session); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM csrf_nonces WHERE session_id=? AND expires_at<=UTC_TIMESTAMP(6)`, session); err != nil {
		return "", err
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM csrf_nonces WHERE session_id=? AND consumed_at IS NULL AND expires_at>UTC_TIMESTAMP(6)`, session).Scan(&count); err != nil {
		return "", err
	}
	if count >= 20 {
		return "", ErrLimit
	}
	raw, err := auth.NewSessionID()
	if err != nil {
		return "", err
	}
	digest, err := Digest(raw)
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO csrf_nonces (nonce_hash,session_id,method,resource_path,expires_at,created_at,updated_at) VALUES (?,?,?,?,DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 60 SECOND),UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))`, digest, session, method, path)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return raw, nil
}

// Consume executes inside the caller's business/audit transaction. Rollback
// restores this update, allowing retry before expiry after a failed write.
func Consume(ctx context.Context, tx *sql.Tx, session, method, path, raw string) error {
	digest, err := Digest(raw)
	if err != nil {
		return err
	}
	if err = lockSession(ctx, tx, session); err != nil {
		return err
	}
	var storedSession, storedMethod, storedPath string
	var expires time.Time
	var consumed sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT session_id,method,resource_path,expires_at,consumed_at FROM csrf_nonces WHERE nonce_hash=? FOR UPDATE`, digest).Scan(&storedSession, &storedMethod, &storedPath, &expires, &consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	if storedSession != session || storedMethod != method || storedPath != path || consumed.Valid || !expires.After(time.Now().UTC()) {
		return ErrInvalid
	}
	_, err = tx.ExecContext(ctx, `UPDATE csrf_nonces SET consumed_at=UTC_TIMESTAMP(6),updated_at=UTC_TIMESTAMP(6) WHERE nonce_hash=?`, digest)
	return err
}
