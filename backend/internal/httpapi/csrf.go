package httpapi

import (
	"campusclaw/internal/audit"
	"campusclaw/internal/catalog"
	"campusclaw/internal/csrf"
	"campusclaw/internal/logging"
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var skillPath = regexp.MustCompile(`^/api/skills/[A-Za-z0-9_-]{1,64}$`)

func (s *Server) issueCSRFNonce(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if u.Role != "teacher" {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if !sameOrigin(r) || r.Header.Get("Sec-Fetch-Site") == "cross-site" || u.CSRFToken == "" || subtle.ConstantTimeCompare([]byte(u.CSRFToken), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
		writeError(w, http.StatusForbidden, "csrf_invalid")
		return
	}
	q := r.URL.Query()
	path := q.Get("path")
	if q.Get("method") != "PATCH" || len(q) != 2 || len(q["path"]) != 1 || len(q["method"]) != 1 {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	var err error
	if skillPath.MatchString(path) {
		_, err = s.catalog.GetSkill(r.Context(), strings.TrimPrefix(path, "/api/skills/"))
	} else if strings.HasPrefix(path, "/api/assistants/") {
		raw := strings.TrimPrefix(path, "/api/assistants/")
		id, valid := parsePositiveID(raw)
		if !valid || strconv.FormatInt(id, 10) != raw {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		_, err = s.catalog.GetAssistant(r.Context(), id, u.ClassID)
	} else {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	raw, err := csrf.Issue(r.Context(), s.db, u.sessionID, "PATCH", path)
	if errors.Is(err, csrf.ErrLimit) {
		writeError(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	if errors.Is(err, csrf.ErrInvalid) {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"nonce": raw, "expires_in": 60})
}

func (s *Server) configurationSecurity(r *http.Request, u *User, kind, id, path, key string) catalog.Security {
	_, bearer, _ := sessionIDFromRequest(s.cfg.SessionSecret, r)
	return catalog.Security{SessionID: u.sessionID, Nonce: r.Header.Get("X-CSRF-Nonce"), Path: path, RequireNonce: !bearer, Audit: audit.Entry{OccurredAt: time.Now().UTC(), OperatorID: u.ID, OperatorUsername: u.Username, OperatorRole: u.Role, ClassID: u.ClassID, Operation: "config.change", ObjectType: kind, ObjectID: kind + ":" + id, SkillKey: key, RequestID: logging.RequestID(r.Context())}}
}

func (s *Server) nonceError(w http.ResponseWriter, r *http.Request, u *User, err error) bool {
	if errors.Is(err, csrf.ErrInvalid) {
		s.recordAudit(r, u, "csrf.check", "request", r.URL.Path, audit.StatusDenied, "", nil, nil, "csrf_invalid")
		writeError(w, http.StatusForbidden, "csrf_invalid")
		return true
	}
	if errors.Is(err, catalog.ErrForbidden) {
		writeError(w, http.StatusForbidden, "forbidden")
		return true
	}
	return false
}
