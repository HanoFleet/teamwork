package httpapi

import (
	"campusclaw/internal/audit"
	"campusclaw/internal/grading"
	"net/http"
)

func (s *Server) getGradeResult(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, 404, "not_found")
		return
	}
	result, err := s.grades.GradeResult(r.Context(), actorOf(u), id)
	if mapGradeErr(w, err) {
		return
	}
	if result == nil {
		writeJSON(w, 200, map[string]any{"result": nil, "revision": 0})
		return
	}
	writeJSON(w, 200, map[string]any{"result": resultJSON(result), "revision": result.Revision})
}
func (s *Server) overrideGradeResult(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if u.Role != "teacher" {
		s.recordAudit(r, u, "grade.override", "submission", r.PathValue("id"), audit.StatusDenied, "grade", nil, nil, "forbidden")
		writeError(w, 403, "forbidden")
		return
	}
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, 404, "not_found")
		return
	}
	var req struct {
		Version  *int `json:"submission_version"`
		Revision *int `json:"base_revision"`
		Score    *int `json:"score"`
	}
	if !decodeJSONBody(w, r, &req) {
		return
	}
	if req.Version == nil || req.Revision == nil || req.Score == nil {
		writeError(w, 400, "invalid_request")
		return
	}
	result, err := s.grades.Override(r.Context(), actorOf(u), id, grading.Override{SubmissionVersion: *req.Version, BaseRevision: *req.Revision, Score: *req.Score})
	if mapGradeErr(w, err) {
		return
	}
	writeJSON(w, 200, map[string]any{"result": resultJSON(&result), "revision": result.Revision})
}
