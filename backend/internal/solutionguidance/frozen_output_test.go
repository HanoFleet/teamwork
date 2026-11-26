package solutionguidance

import (
	"encoding/json"
	"errors"
	"testing"
)

// Approved frozen answer variants remain rejected structurally, without a
// mathematical blacklist in the production path.
func TestFrozenAnswerVariants(t *testing.T) {
	for _, answer := range []string{"x=2", "x = 2", "x＝2", "答案是2", "两", "2", `\(x=2\)`} {
		extra, _ := json.Marshal(map[string]any{"hint_ids": []string{"h1"}, "answer": answer})
		unknown, _ := json.Marshal(map[string]any{"hint_ids": []string{answer}})
		for _, raw := range [][]byte{extra, unknown, []byte(answer)} {
			if result, err := MapSelection(raw, hints()); !errors.Is(err, ErrOutput) || result != nil {
				t.Fatalf("answer variant accepted: %q", raw)
			}
		}
	}
}
