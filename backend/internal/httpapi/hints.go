package httpapi

import (
	"campusclaw/internal/audit"
	"campusclaw/internal/grading"
	"campusclaw/internal/logging"
	"campusclaw/internal/solutionguidance"
	"errors"
	"github.com/oklog/ulid/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *Server) runHints(w http.ResponseWriter, r *http.Request, u *User, key string) {
	var req struct {
		AssignmentID int64  `json:"assignment_id"`
		SubmissionID int64  `json:"submission_id"`
		Question     string `json:"question"`
	}
	if !decodeJSONBody(w, r, &req) {
		return
	}
	started := time.Now()
	ctx, capture := audit.Capture(r.Context(), strings.HasPrefix(strings.ToLower(s.cfg.ChatURL), "local"))
	r = r.WithContext(ctx)
	var err error
	var payload any
	object := "assignment:" + strconv.FormatInt(req.AssignmentID, 10)
	if key == "guide" {
		var hints []string
		hints, err = s.guidance.Guide(r.Context(), actorOf(u), req.AssignmentID, req.Question)
		payload = map[string]any{"hints": hints}
	} else {
		object = "submission:" + strconv.FormatInt(req.SubmissionID, 10)
		var text string
		text, err = s.mistakes.Explain(r.Context(), actorOf(u), req.SubmissionID, req.Question)
		payload = map[string]any{"explanation": text}
	}
	duration := int(time.Since(started).Milliseconds())
	status, code := audit.StatusSuccess, ""
	if err != nil {
		status = audit.StatusFailure
		code = "unavailable"
		switch {
		case errors.Is(err, solutionguidance.ErrContext):
			code = "context_unavailable"
		case errors.Is(err, solutionguidance.ErrOutput):
			code = "invalid_model_output"
		case errors.Is(err, grading.ErrInvalid):
			code = "invalid_request"
			status = audit.StatusDenied
		case errors.Is(err, grading.ErrNotFound):
			code = "not_found"
			status = audit.StatusDenied
		}
	}
	entry := audit.Entry{OperatorID: u.ID, OperatorUsername: u.Username, OperatorRole: u.Role, ClassID: u.ClassID, Operation: "skill.run", ObjectType: "skill", ObjectID: object, ResultStatus: status, SkillKey: key, DurationMS: &duration, Usage: capture.Value(), ErrorCode: code, RequestID: logging.RequestID(r.Context())}
	if s.audit == nil || s.audit.Observe(r.Context(), ulid.Make().String(), entry) != nil {
		writeError(w, 503, "unavailable")
		return
	}
	if err == nil {
		writeJSON(w, 200, payload)
		return
	}
	switch code {
	case "context_unavailable":
		writeError(w, 409, code)
	case "invalid_model_output":
		writeError(w, 503, code)
	default:
		mapGradeErr(w, err)
	}
}
