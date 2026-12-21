//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestUndefinedTermGraph — an undefined term violates; a defined one does not
package validate

import "testing"

func TestUndefinedTermGraph(t *testing.T) {
	cases := []struct {
		f    termFact
		want bool
	}{
		{termFact{Defined: false}, true},
		{termFact{Defined: true}, false},
	}
	for _, c := range cases {
		if got := undefinedTermGraph(c.f); got != c.want {
			t.Errorf("violates(%+v) = %v, want %v", c.f, got, c.want)
		}
	}
}
