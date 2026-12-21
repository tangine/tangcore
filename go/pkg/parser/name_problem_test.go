//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNameProblem — every ill-formed-name rule and a well-formed name
package parser

import "testing"

func TestNameProblem(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", "empty name"}, {"a\xffb", "invalid UTF-8"}, {"a\x00b", "control character in name"},
		{"a\tb", "control character in name"}, {" a", "leading or trailing whitespace in name"},
		{"a ", "leading or trailing whitespace in name"}, {"a  b", "consecutive spaces in name"},
		{"balance sufficient", ""}, {"주문 접수", ""},
	} {
		if got := nameProblem(tc.in); got != tc.want {
			t.Errorf("nameProblem(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
