//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseEveryClauseShape — an every interval must look like a clock time or an ASCII duration token (KO shape)
package parser

import "testing"

func TestParseEveryClauseShape(t *testing.T) {
	for _, ok := range []string{"30s", "1h30m", "500ms", "1hour", "7:00", "12:30", "0s"} {
		if iv, _, err := parseEveryClause(ok, "t.md", 1); err != nil || iv != ok {
			t.Errorf("%q: got %q, %v", ok, iv, err)
		}
	}
	for _, bad := range []string{"1 day", "3일", "x1h", "7:0", "123:00", "a:bc", "1h!"} {
		if _, _, err := parseEveryClause(bad, "t.md", 1); err == nil {
			t.Errorf("%q: want a shape error", bad)
		}
	}
}
