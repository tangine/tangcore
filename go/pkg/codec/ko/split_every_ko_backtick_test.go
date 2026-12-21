//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSplitEveryKoBacktick — a 마다 inside a backtick name does not end the interval
package ko

import (
	"testing"
)

func TestSplitEveryKoBacktick(t *testing.T) {
	raw, rest := splitEveryKo("7:00, `마다` 까지")
	if raw != "7:00" || rest != ", `마다` 까지" {
		t.Errorf("got %q, %q", raw, rest)
	}
	iv, until, err := parseEveryClauseKo(" 7:00, `마다` 까지", 1, "t.md")
	if err != nil || iv != "7:00" || until != "마다" {
		t.Errorf("parseEveryClauseKo = %q, %q, %v", iv, until, err)
	}
}
