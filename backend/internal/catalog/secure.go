package catalog

import (
	"campusclaw/internal/audit"
	"campusclaw/internal/csrf"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrForbidden = errors.New("forbidden")

type Security struct {
	SessionID, Nonce, Path string
	RequireNonce           bool
	Audit                  audit.Entry
}

func (s *Store) beginSecure(ctx context.Context, security Security) (*sql.Tx, error) {
	if security.Audit.OperatorRole != "teacher" {
		return nil, ErrForbidden
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if security.RequireNonce {
		if err = csrf.Consume(ctx, tx, security.SessionID, "PATCH", security.Path, security.Nonce); err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	return tx, nil
}
func commitSecure(ctx context.Context, tx *sql.Tx, security Security, started time.Time) error {
	entry := security.Audit
	entry.ResultStatus = audit.StatusSuccess
	ms := int(time.Since(started).Milliseconds())
	entry.DurationMS = &ms
	if err := audit.AppendTx(ctx, tx, entry); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) UpdateSkillSecure(ctx context.Context, key string, patch SkillPatch, security Security) (Skill, error) {
	started := time.Now()
	tx, err := s.beginSecure(ctx, security)
	if err != nil {
		return Skill{}, err
	}
	defer tx.Rollback()
	read := func() (Skill, error) {
		var v Skill
		err := tx.QueryRowContext(ctx, `SELECT id,COALESCE(skill_key,''),name,COALESCE(description,''),enabled,COALESCE(updated_at,UTC_TIMESTAMP()) FROM skills WHERE skill_key=?`, key).Scan(&v.ID, &v.Key, &v.Name, &v.Description, &v.Enabled, &v.UpdatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrNotFound
		}
		return v, err
	}
	if _, err = read(); err != nil {
		return Skill{}, err
	}
	sets := []string{}
	args := []any{}
	if patch.Name != nil {
		sets = append(sets, "name=?")
		args = append(args, strings.TrimSpace(*patch.Name))
	}
	if patch.Description != nil {
		sets = append(sets, "description=?")
		args = append(args, strings.TrimSpace(*patch.Description))
	}
	if patch.Enabled != nil {
		sets = append(sets, "enabled=?")
		args = append(args, *patch.Enabled)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at=UTC_TIMESTAMP()")
		args = append(args, key)
		if _, err = tx.ExecContext(ctx, fmt.Sprintf("UPDATE skills SET %s WHERE skill_key=?", strings.Join(sets, ",")), args...); err != nil {
			return Skill{}, err
		}
	}
	result, err := read()
	if err != nil {
		return Skill{}, err
	}
	if err = commitSecure(ctx, tx, security, started); err != nil {
		return Skill{}, err
	}
	return result, nil
}
func (s *Store) UpdateAssistantSecure(ctx context.Context, id, classID int64, patch AssistantPatch, security Security) (Assistant, error) {
	started := time.Now()
	tx, err := s.beginSecure(ctx, security)
	if err != nil {
		return Assistant{}, err
	}
	defer tx.Rollback()
	read := func() (Assistant, error) {
		var v Assistant
		err := tx.QueryRowContext(ctx, `SELECT id,class_id,name,COALESCE(system_prompt,''),enabled,COALESCE(updated_at,UTC_TIMESTAMP()) FROM assistants WHERE id=? AND class_id=?`, id, classID).Scan(&v.ID, &v.ClassID, &v.Name, &v.SystemPrompt, &v.Enabled, &v.UpdatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrNotFound
		}
		return v, err
	}
	if _, err = read(); err != nil {
		return Assistant{}, err
	}
	sets := []string{}
	args := []any{}
	if patch.Name != nil {
		sets = append(sets, "name=?")
		args = append(args, strings.TrimSpace(*patch.Name))
	}
	if patch.SystemPrompt != nil {
		sets = append(sets, "system_prompt=?")
		args = append(args, strings.TrimSpace(*patch.SystemPrompt))
	}
	if patch.Enabled != nil {
		sets = append(sets, "enabled=?")
		args = append(args, *patch.Enabled)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at=UTC_TIMESTAMP()")
		args = append(args, id, classID)
		if _, err = tx.ExecContext(ctx, fmt.Sprintf("UPDATE assistants SET %s WHERE id=? AND class_id=?", strings.Join(sets, ",")), args...); err != nil {
			return Assistant{}, err
		}
	}
	result, err := read()
	if err != nil {
		return Assistant{}, err
	}
	if err = commitSecure(ctx, tx, security, started); err != nil {
		return Assistant{}, err
	}
	return result, nil
}
