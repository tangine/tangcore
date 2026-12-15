//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestEffectCond — effectCond renders always / unless / when with and without a certainty gate
package tangocli

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/effects"
)

// TestEffectCond covers every branch of effectCond.
func TestEffectCond(t *testing.T) {
	cases := []struct {
		e    effects.Entry
		want string
	}{
		{effects.Entry{}, "always"},
		{effects.Entry{Case: "c", Unless: true}, "unless c"},
		{effects.Entry{Case: "c", Certainty: &ast.Certainty{Op: "at least", Percent: 75}}, "when c if at least 75% certain"},
		{effects.Entry{Case: "c"}, "when c"},
	}
	for _, c := range cases {
		if got := effectCond(c.e); got != c.want {
			t.Errorf("effectCond(%+v) = %q, want %q", c.e, got, c.want)
		}
	}
}
