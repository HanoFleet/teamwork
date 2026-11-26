package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"unicode/utf8"
)

type Hint struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type HintCatalog struct {
	ProblemKey    string
	Hints         []Hint
	ContentSource string
}

// ReviewedHints is deliberately read-only: no public content approval endpoint.
// A fixture's synthetic_test source records simulated review, not real signoff.
func (s *Store) ReviewedHints(ctx context.Context, assignmentID, classID int64) (HintCatalog, error) {
	var c HintCatalog
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT c.problem_key,c.hints_json,c.content_source
 FROM assignment_hint_catalogs c JOIN assignments a ON a.id=c.assignment_id
 JOIN users u ON u.id=c.reviewed_by
 WHERE c.assignment_id=? AND a.class_id=? AND u.class_id=a.class_id
 AND u.role='teacher' AND c.reviewed_at IS NOT NULL`, assignmentID, classID).Scan(&c.ProblemKey, &raw, &c.ContentSource)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, err
	}
	if json.Unmarshal(raw, &c.Hints) != nil || !ValidHints(c) {
		return HintCatalog{}, ErrNotFound
	}
	return c, nil
}

func ValidHints(c HintCatalog) bool {
	if c.ProblemKey == "" || len(c.Hints) < 1 || len(c.Hints) > 3 {
		return false
	}
	seen := map[string]bool{}
	for _, h := range c.Hints {
		n := utf8.RuneCountInString(h.Text)
		if h.ID == "" || seen[h.ID] || n < 1 || n > 500 {
			return false
		}
		seen[h.ID] = true
	}
	return true
}
