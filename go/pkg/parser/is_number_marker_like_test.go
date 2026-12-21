//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsNumberMarkerLike — digits followed by "." or ")" are number markers; other shapes are not
package parser

import "testing"

func TestIsNumberMarkerLike(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"1)", true}, {"12.x", true}, {"3.", true}, {"1", false}, {"1a", false}, {"a.", false}, {"", false},
	} {
		if got := isNumberMarkerLike(tc.in); got != tc.want {
			t.Errorf("isNumberMarkerLike(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
