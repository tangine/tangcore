//ff:func feature=tango type=validator control=sequence
//ff:what TestDoOutputOverlapErrs — a whole key and a path under it overlap in either order; distinct keys, equal paths and empty keys do not
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDoOutputOverlapErrs(t *testing.T) {
	outs := []ast.DoOutput{
		{Key: "k", Name: "a"}, {Key: "k", Sub: "s", Name: "b"}, // whole then sub
		{Key: "m", Sub: "s", Name: "c"}, {Key: "m", Sub: "t", Name: "d"}, {Key: "m", Name: "e"}, // sub then whole
		{Key: "n", Name: "f"}, {Key: "n", Name: "g"}, // equal paths: doOutputErrs' rule
		{Key: "", Name: "h"}, {Key: "", Sub: "s", Name: "i"}, // empty keys are not compared
	}
	errs := overlapTexts(doOutputOverlapErrs("o.md", `provides "p"`, ast.Span{Line: 4}, outs))
	want := []string{
		`o.md:4: provides "p": do outputs write ctx["k"] and ctx["k"]["s"], which overlap`,
		`o.md:4: provides "p": do outputs write ctx["m"] and ctx["m"]["s"], which overlap`,
	}
	if len(errs) != len(want) || errs[0] != want[0] || errs[1] != want[1] {
		t.Fatalf("got %q, want %q", errs, want)
	}
}
