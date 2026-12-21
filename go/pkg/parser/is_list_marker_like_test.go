//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsListMarkerLike — bullet-like and number-like lines that are not "- "/"N. " items
package parser

import "testing"

func TestIsListMarkerLike(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"", false}, {"-x", true}, {"-", true}, {"---", true}, {"* a", true}, {"*", true},
		{"+\ta", true}, {"**bold**", false}, {"+1", false}, {"1) a", true}, {"plain", false},
	} {
		if got := isListMarkerLike(tc.in); got != tc.want {
			t.Errorf("isListMarkerLike(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
