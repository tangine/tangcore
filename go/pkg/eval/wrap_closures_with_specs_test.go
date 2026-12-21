//ff:func feature=tangdown type=engine control=sequence
//ff:what TestWrapClosuresWithSpecs — owned and supplied Backing merge into the scope; conflicts return the error as evidence
package eval

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestWrapClosuresWithSpecs(t *testing.T) {
	var seen tangine.Backing
	compiled := map[string]evalFunc{"r": func(sc *scope) (float64, any) { seen = sc.backing; return 1, "ok" }}
	derived := map[string]tangine.Backing{"r": {&derivedSpec{name: "owned"}}}
	fns := wrapClosuresWithSpecs([]ast.InlineRule{{Name: "r"}}, compiled, derived)

	got, ev := fns["r"](tangine.NewContext(), tangine.Backing{&testSpec{Name: "supplied"}})
	if got != 1 || ev != "ok" || len(seen) != 2 || seen[0].SpecName() != "owned" || seen[1].SpecName() != "supplied" {
		t.Fatalf("merged call = %v,%v backing=%v", got, ev, seen)
	}

	got, ev = fns["r"](tangine.NewContext(), tangine.Backing{&testSpec{Name: "owned"}})
	err, isErr := ev.(error)
	if got != -1 || !isErr || !strings.Contains(err.Error(), `conflicting Spec "owned"`) {
		t.Fatalf("conflict = %v,%v, want -1 with the merge error", got, ev)
	}
}
