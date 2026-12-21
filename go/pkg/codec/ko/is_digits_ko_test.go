//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsDigitsKo — non-empty all-ASCII-digit strings
package ko

import (
	"testing"
)

func TestIsDigitsKo(t *testing.T) {
	cases := map[string]bool{"": false, "0": true, "0930": true, "1a": false, "３": false}
	for in, want := range cases {
		if got := isDigitsKo(in); got != want {
			t.Errorf("isDigitsKo(%q) = %v, want %v", in, got, want)
		}
	}
}
