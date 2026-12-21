//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestIsNameless — names gen keeps nothing of vs names with an identifier
package validate

import "testing"

func TestIsNameless(t *testing.T) {
	for _, n := range []string{"中文", "😀", "ㄱㄴ", ""} {
		if !isNameless(n) {
			t.Errorf("%q should be nameless", n)
		}
	}
	for _, n := range []string{"a", "출금", "1"} {
		if isNameless(n) {
			t.Errorf("%q should have an identifier", n)
		}
	}
}
