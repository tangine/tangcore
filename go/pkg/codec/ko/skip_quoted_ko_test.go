//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSkipQuotedKo — closing quote index, or len(s) when unclosed
package ko

import "testing"

func TestSkipQuotedKo(t *testing.T) {
	if got := skipQuotedKo("a\"b\"c", 1); got != 3 {
		t.Errorf("closed: %d", got)
	}
	if got := skipQuotedKo("a`bc", 1); got != 4 {
		t.Errorf("unclosed: %d", got)
	}
}
