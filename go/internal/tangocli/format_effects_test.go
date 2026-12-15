//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestFormatEffects — formatEffects renders a tab-aligned do-statement effect table
package tangocli

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/effects"
)

// TestFormatEffects covers every branch of formatEffects: the zero-iteration
// loop over an empty slice, and both outcomes of the e.Once conditional and the owner/condition column
// within a non-empty slice.
func TestFormatEffects(t *testing.T) {
	cases := []struct {
		name    string
		entries []effects.Entry
		want    string
	}{
		{
			name:    "empty entries produce empty output",
			entries: nil,
			want:    "",
		},
		{
			name: "once entry renders the once marker",
			entries: []effects.Entry{
				{Owner: `provides "transfer"`, Func: ast.Ref{Alias: "bank", Name: "withdraw"}, Once: true, Case: "can withdraw"},
			},
			want: "do bank.withdraw once (provides \"transfer\" / when can withdraw)\n",
		},
		{
			name: "multiple entries with mixed once flags and bare refs",
			entries: []effects.Entry{
				{Owner: "internal line 9", Func: ast.Ref{Name: "log"}, Once: true},
				{Owner: `provides "p"`, Func: ast.Ref{Alias: "bank", Name: "refund"}, Case: "c2", Unless: true},
			},
			want: "do log         once (internal line 9 / always)\n" +
				"do bank.refund      (provides \"p\" / unless c2)\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := formatEffects(c.entries); got != c.want {
				t.Errorf("formatEffects() =\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}
