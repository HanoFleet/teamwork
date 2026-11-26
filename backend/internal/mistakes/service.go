// Package mistakes restricts explanation to the current student's submission.
package mistakes

import (
	"campusclaw/internal/grading"
	"campusclaw/internal/solutionguidance"
	"context"
)

type Service struct{ Guidance *solutionguidance.Service }

func (s *Service) Explain(ctx context.Context, a grading.Actor, id int64, q string) (string, error) {
	return s.Guidance.Explain(ctx, a, id, q)
}
