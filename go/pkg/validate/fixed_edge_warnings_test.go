package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"testing"
)

func TestFixedEdgeWarnings(t *testing.T) {
	half, one, rate, zero := .5, 1., .2, 0.
	doc := &ast.Document{Cases: []ast.Case{{Attacks: []ast.Attack{
		{Growth: &rate, Ceiling: &one, Line: 5},
		{Force: &half, Decay: &rate, Floor: &half, Line: 9},
		{Growth: &rate}, {Growth: &zero, Ceiling: &one}, {Decay: &rate}, {Force: &half, Growth: &rate, Ceiling: &one},
	}}}}
	w := lintDiagnostics(doc)
	if len(w) != 2 || w[0].Pos.Line != 5 || w[1].Pos.Line != 9 || w[0].Code != diag.CodeFixedEdge || w[1].Severity != diag.Warning {
		t.Fatal(w)
	}
}
