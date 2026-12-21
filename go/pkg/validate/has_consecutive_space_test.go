//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestHasConsecutiveSpace — two adjacent whitespace runes, ASCII or ideographic
package validate

import "testing"

func TestHasConsecutiveSpace(t *testing.T) {
	for in, want := range map[string]bool{"a  b": true, "a 　b": true, "a b c": false, "": false} {
		if got := hasConsecutiveSpace(in); got != want {
			t.Errorf("hasConsecutiveSpace(%q) = %v, want %v", in, got, want)
		}
	}
}
