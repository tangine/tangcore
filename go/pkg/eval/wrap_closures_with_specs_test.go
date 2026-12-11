//ff:func feature=tango type=engine control=sequence
//ff:what TestWrapClosuresWithSpecs — owned and supplied Specs merge into the scope; conflicts return the error as evidence
package eval

import (
	"strings"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestWrapClosuresWithSpecs(t *testing.T) {
	var seen toulmin.Specs
	compiled := map[string]evalFunc{"r": func(sc *scope) (float64, any) { seen = sc.specs; return 1, "ok" }}
	derived := map[string]toulmin.Specs{"r": {&derivedSpec{name: "owned"}}}
	fns := wrapClosuresWithSpecs([]ast.InlineRule{{Name: "r"}}, compiled, derived)

	got, ev := fns["r"](toulmin.NewContext(), toulmin.Specs{&testSpec{Name: "supplied"}})
	if got != 1 || ev != "ok" || len(seen) != 2 || seen[0].SpecName() != "owned" || seen[1].SpecName() != "supplied" {
		t.Fatalf("merged call = %v,%v specs=%v", got, ev, seen)
	}

	got, ev = fns["r"](toulmin.NewContext(), toulmin.Specs{&testSpec{Name: "owned"}})
	err, isErr := ev.(error)
	if got != -1 || !isErr || !strings.Contains(err.Error(), `conflicting Spec "owned"`) {
		t.Fatalf("conflict = %v,%v, want -1 with the merge error", got, ev)
	}
}
