//ff:func feature=tangdown type=parser control=sequence
//ff:what TestWithMissKo — a given error passes through, a miss after a block is an error, a plain miss backtracks
package ko

import (
	"errors"
	"testing"
)

// TestWithMissKo checks the three withMissKo outcomes.
func TestWithMissKo(t *testing.T) {
	boom := errors.New("boom")
	if _, _, rest, ok, err := withMissKo("s", false, boom, 1, "t.md"); err != boom || ok || rest != "s" {
		t.Errorf("pass-through: %q %v %v", rest, ok, err)
	}
	if _, _, rest, ok, err := withMissKo("s", true, nil, 1, "t.md"); err == nil || ok || rest != "s" {
		t.Errorf("after block: %q %v %v", rest, ok, err)
	}
	if terms, args, rest, ok, err := withMissKo("s", false, nil, 1, "t.md"); err != nil || ok || rest != "s" || terms != nil || args != nil {
		t.Errorf("backtrack: %v %v %q %v %v", terms, args, rest, ok, err)
	}
}
