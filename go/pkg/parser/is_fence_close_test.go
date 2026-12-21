//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsFenceClose — same char, long enough, nothing after; otherwise not a close
package parser

import "testing"

func TestIsFenceClose(t *testing.T) {
	if !isFenceClose("````  ", '`', 3) {
		t.Fatal("expected a longer backtick run to close")
	}
	for _, line := range []string{"~~~", "``", "``` x", "text"} {
		if isFenceClose(line, '`', 3) {
			t.Errorf("isFenceClose(%q) should be false", line)
		}
	}
}
