package csrf

import (
	"strings"
	"testing"
)

func TestDigestRejectsInvalidAndDoesNotStoreRaw(t *testing.T) {
	for _, raw := range []string{"", strings.Repeat("a", 63), strings.Repeat("z", 64), strings.Repeat("a", 65)} {
		if _, err := Digest(raw); err != ErrInvalid {
			t.Fatal("invalid nonce accepted")
		}
	}
	raw := strings.Repeat("a", 64)
	hash, err := Digest(raw)
	if err != nil || len(hash) != 64 || hash == raw {
		t.Fatal("digest must be a distinct SHA256")
	}
	other, _ := Digest(strings.Repeat("b", 64))
	if hash == other {
		t.Fatal("different nonces collide")
	}
}
