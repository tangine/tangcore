//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoCondKo — bare 면, 아니면, 확신 gate, bad gate, and stray condition text
package ko

import "testing"

// TestParseDoCondKo checks the outcomes of parseDoCondKo: a bare 면 gives no
// gate, 이/가 아니면 gives unless, a 확신 gate gives its Certainty, and a
// malformed gate or other text is an error.
func TestParseDoCondKo(t *testing.T) {
	if c, u, err := parseDoCondKo(" 면 ", 1, "t.md"); err != nil || c != nil || u {
		t.Errorf("bare 면 = %+v, %v, %v", c, u, err)
	}
	for _, in := range []string{" 이 아니면 ", " 가 아니면 "} {
		if c, u, err := parseDoCondKo(in, 1, "t.md"); err != nil || c != nil || !u {
			t.Errorf("%q = %+v, %v, %v", in, c, u, err)
		}
	}
	if c, u, err := parseDoCondKo(" 확신 75% 이상이면 ", 1, "t.md"); err != nil || c == nil || c.Percent != 75 || c.Op != "at least" || u {
		t.Errorf("gate = %+v, %v, %v", c, u, err)
	}
	for _, in := range []string{" 확신 150% 이상이면 ", " 그리고 "} {
		if _, _, err := parseDoCondKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
