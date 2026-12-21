//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestKindPhrase — rule, do and unknown kinds
package gen

import "testing"

func TestKindPhrase(t *testing.T) {
	cases := map[funcKind]string{
		funcKindRule:    "a rule function",
		funcKindDo:      "a do function",
		funcKindUnknown: "neither a rule nor a do function (its signature matches neither form)",
	}
	for k, want := range cases {
		if got := kindPhrase(k); got != want {
			t.Errorf("%v: got %q, want %q", k, got, want)
		}
	}
}
