//ff:func feature=tango type=codegen control=sequence
//ff:what Only cases with explicit reporting levels retain a trace in mixed packages
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCaseHasLevel(t *testing.T) {
	plain := ast.Case{Name: "plain", Nodes: []ast.Node{{Name: "normal", Role: ast.GeneralRule}}}
	traced := ast.Case{Name: "reported", Nodes: []ast.Node{{Name: "normal", Role: ast.GeneralRule}, {Name: "violation", Role: ast.CounterRule, Level: ast.LevelReview}}}
	var w strings.Builder
	docs := []*ast.Document{{Cases: []ast.Case{plain}}, {Cases: []ast.Case{traced}}}
	writeSharedHelpers(&w, collectFlags(docs[0]))
	if !strings.Contains(w.String(), "g.Evaluate(ctx)") {
		t.Fatal(w.String())
	}
	w.Reset()
	writeSharedHelpers(&w, packageHelperFlags(docs))
	for _, doc := range docs {
		if err := renderCase(&w, &genContext{Doc: doc}, doc.Cases[0]); err != nil {
			t.Fatal(err)
		}
	}
	got := w.String()
	if !strings.Contains(got, "Trace: tangoTracedCases[g]") || !strings.Contains(got, "tangoTracedCases[reportedGraph] = true") || strings.Contains(got, "tangoTracedCases[plainGraph]") {
		t.Fatal(got)
	}
}
