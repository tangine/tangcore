//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestUsageParamName — valid line, no colon, empty name, quoted name, quoted wildcard "*", empty type
package gen

import "testing"

func TestUsageParamName(t *testing.T) {
	cases := map[string]string{
		"  user-id : int64 ": "user-id",
		"  noColon":          "",
		"  : int64":          "",
		`  "a": int64`:       "",
		`  'a': int64`:       "",
		`  "*": any`:         "*",
		`  '*': any`:         "*",
		"  a:":               "",
		"  a:   ":            "",
	}
	for line, want := range cases {
		got, ok := usageParamName(line)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q, %v, want %q", line, got, ok, want)
		}
	}
}
