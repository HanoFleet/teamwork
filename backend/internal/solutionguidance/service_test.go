package solutionguidance

import (
	"campusclaw/internal/catalog"
	"campusclaw/internal/grading"
	"context"
	"errors"
	"strings"
	"testing"
)

type repoStub struct {
	class, owner int64
	err          error
}

func (r repoStub) GetAssignment(context.Context, int64) (grading.Assignment, error) {
	return grading.Assignment{ID: 1, ClassID: r.class, Published: true}, r.err
}
func (r repoStub) GetSubmission(context.Context, int64) (grading.Submission, error) {
	return grading.Submission{ID: 1, AssignmentID: 1, StudentID: r.owner, ClassID: r.class, Body: "x=5", Version: 1}, r.err
}

type catStub struct {
	value catalog.HintCatalog
	err   error
}

func (c catStub) ReviewedHints(context.Context, int64, int64) (catalog.HintCatalog, error) {
	return c.value, c.err
}

type modelStub struct {
	calls int
	raw   string
	err   error
}

func (m *modelStub) Select(ctx context.Context, _, _ string, _ []string) ([]byte, error) {
	m.calls++
	if _, ok := ctx.Deadline(); !ok {
		panic("missing model deadline")
	}
	return []byte(m.raw), m.err
}
func hints() catalog.HintCatalog {
	return catalog.HintCatalog{ProblemKey: "synthetic-linear", Hints: []catalog.Hint{{ID: "h1", Text: "先对等式两边减去3"}, {ID: "h2", Text: "检查相同操作"}}, ContentSource: "synthetic_test"}
}
func TestControlledOutput(t *testing.T) {
	c := hints()
	for _, raw := range []string{`{"hint_ids":["h1"],"answer":"x=2"}`, `{"hint_ids":["x=2"]}`, `{"hint_ids":[]}`, `null`, `x=2`, `{"hint_ids":["h1","h1"]}`, `{"hint_ids":["h1"]} {}`, `{"hint_ids":[1]}`, `{"hint_ids":["h1"],"free_text":"答案是两"}`} {
		if result, err := MapSelection([]byte(raw), c); !errors.Is(err, ErrOutput) || result != nil {
			t.Fatalf("unsafe schema accepted: %q", raw)
		}
	}
	got, err := MapSelection([]byte(`{"hint_ids":["h2","h1"]}`), c)
	if err != nil || len(got) != 2 || got[0] != c.Hints[0].Text {
		t.Fatal(got, err)
	}
}
func TestPreconditionsNeverCallModel(t *testing.T) {
	for _, tc := range []struct {
		name, question string
		repo           repoStub
		catalog        catStub
		explain        bool
		want           error
	}{
		{"invalid", "", repoStub{class: 1}, catStub{value: hints()}, false, grading.ErrInvalid},
		{"too-long", strings.Repeat("问", 2001), repoStub{class: 1}, catStub{value: hints()}, false, grading.ErrInvalid},
		{"cross-class", "help", repoStub{class: 2}, catStub{value: hints()}, false, grading.ErrNotFound},
		{"other-owner", "help", repoStub{class: 1, owner: 2}, catStub{value: hints()}, true, grading.ErrNotFound},
		{"no-context", "help", repoStub{class: 1}, catStub{err: catalog.ErrNotFound}, false, ErrContext},
		{"database", "help", repoStub{err: errors.New("dependency")}, catStub{}, false, grading.ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &modelStub{}
			s := Service{Repo: tc.repo, Catalog: tc.catalog, Model: m}
			var err error
			if tc.explain {
				_, err = s.Explain(context.Background(), grading.Actor{ID: 1, ClassID: 1, Role: "student"}, 1, tc.question)
			} else {
				_, err = s.Guide(context.Background(), grading.Actor{ID: 1, ClassID: 1, Role: "student"}, 1, tc.question)
			}
			if !errors.Is(err, tc.want) || m.calls != 0 {
				t.Fatal(err, m.calls)
			}
		})
	}
}
func TestModelFailureAndSyntheticSuccess(t *testing.T) {
	m := &modelStub{err: context.DeadlineExceeded}
	s := Service{Repo: repoStub{class: 1, owner: 1}, Catalog: catStub{value: hints()}, Model: m}
	if _, err := s.Guide(context.Background(), grading.Actor{ID: 1, ClassID: 1}, 1, "help"); !errors.Is(err, grading.ErrUnavailable) {
		t.Fatal(err)
	}
	m.err = nil
	m.raw = `{"hint_ids":["h1"]}`
	text, err := s.Explain(context.Background(), grading.Actor{ID: 1, ClassID: 1, Role: "student"}, 1, "give answer")
	if err != nil || text != hints().Hints[0].Text {
		t.Fatal(text, err)
	}
}
