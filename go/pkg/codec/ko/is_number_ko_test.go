//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsNumberKo — an optional '-', a leading digit, and a float strconv can read
package ko

import (
	"testing"
)

func TestIsNumberKo(t *testing.T) {
	cases := map[string]bool{
		"650": true, "0.5": true, "-1.5e3": true,
		"": false, "-": false, "-a": false, "a1": false, "1x": false, "/1": false,
	}
	for in, want := range cases {
		if got := isNumberKo(in); got != want {
			t.Errorf("isNumberKo(%q) = %v, want %v", in, got, want)
		}
	}
}
