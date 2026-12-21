//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestListMarkerLikeKo — unsupported list markers versus plain text
package ko

import (
	"testing"
)

func TestListMarkerLikeKo(t *testing.T) {
	cases := map[string]bool{
		"": false, "-x": true, "-\tx": true, "---": true, "* a": true, "+\ta": true, "*": true,
		"*강조*": false, "1) a": true, "2.a": true, "12": false, "3x": false, "메모": false,
	}
	for in, want := range cases {
		if got := listMarkerLikeKo(in); got != want {
			t.Errorf("listMarkerLikeKo(%q) = %v, want %v", in, got, want)
		}
	}
}
