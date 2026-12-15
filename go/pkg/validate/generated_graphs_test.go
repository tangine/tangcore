//ff:func feature=tango type=test control=iteration dimension=1
//ff:what Compare generated case verdicts with the original warrants and exceptions.
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"testing"
)

func TestGeneratedGraphs(t *testing.T) {
	type question = func(toulmin.Context, toulmin.Backing) (float64, any)
	compare := func(fact any, got bool, warrant question, exceptions ...question) {
		t.Helper()
		ctx := toulmin.NewContext()
		ctx.Set("fact", fact)
		score, _ := warrant(ctx, nil)
		want := score > 0
		for _, exception := range exceptions {
			v, _ := exception(ctx, nil)
			if v > 0 {
				want = false
			}
		}
		if got != want {
			t.Errorf("%+v: got %t, want %t", fact, got, want)
		}
	}
	for _, interval := range []string{"", "1ns", "-10s", "10minutes", "0", "00:00", "23:59", "24:00", "bogus"} {
		compare(interval, intervalGraph(interval), intervalNotPositiveDuration, intervalIsClockTime)
	}
	for bits := 0; bits < 32; bits++ {
		var n ast.Node
		if bits&1 != 0 {
			n.Using = &ast.Ref{}
		}
		if bits&2 != 0 {
			n.With = []string{"term"}
		}
		if bits&4 != 0 {
			n.Args = []ast.DoArg{{}}
		}
		if bits&8 != 0 {
			n.Grounds = []string{"source"}
		}
		binding := bindingFact{Node: n, Declared: bits&16 != 0}
		compare(binding, bindingGraph(binding), nodeCarriesPredicateProps, legacyCaseLocalProps)
	}
	for _, defined := range []bool{true, false} {
		f := termFact{Defined: defined}
		compare(f, undefinedTermGraph(f), termUndefined)
	}
	for _, def := range []ast.Definition{{Kind: ast.ConstDef}, {Kind: ast.ConstDef, SpecRef: &ast.Ref{}}, {Kind: ast.StructDef}, {Kind: ast.FileSpecDef}, {Kind: ast.StringListDef}} {
		compare(def, termSpecGraph(def), definitionNotSpec, listOrFileDefinition, constWithSpecRef)
	}
	for depth := 1; depth <= 5; depth++ {
		for _, parent := range []ast.DoArgKind{ast.ArrayArg, ast.ObjectArg} {
			for _, kind := range []ast.DoArgKind{ast.ArrayArg, ast.ObjectArg} {
				f := nestingFact{Depth: depth, Parent: parent, Kind: kind}
				compare(f, nestingGraph(f), containerTooDeep, arrayElementObject)
			}
		}
	}
}
