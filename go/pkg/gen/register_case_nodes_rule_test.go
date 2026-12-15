//ff:func feature=tango type=codegen control=sequence
//ff:what TestRegisterCaseNodesRuleBinding — a node bound to a rule inherits its With, `{…}` args (node values first) and Grounds once
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRegisterCaseNodesRuleBinding(t *testing.T) {
	rule := ast.InlineRule{
		Name:    "fits",
		With:    []string{"limit"},
		Grounds: []string{"usage"},
		Using:   &ast.Ref{Alias: "a", Name: "Fits"},
		Args:    []ast.DoArg{{Name: "hash", Kind: ast.CtxArg, Value: "user", Sub: "hash"}, {Name: "max", Kind: ast.NumberArg, Value: "9"}},
	}
	gc := &genContext{Rules: map[string]ast.InlineRule{"fits": rule}}
	var w strings.Builder
	nodes := registerCaseNodes(&w, gc, ast.Case{Name: "c", Nodes: []ast.Node{{Name: "fits", Role: ast.GeneralRule,
		Args: []ast.DoArg{{Name: "max", Kind: ast.NumberArg, Value: "3"}, {Name: "opts", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "k", Kind: ast.StringArg, Value: "v"}, {Name: "r", Kind: ast.NumberArg, Value: "-2.5"}, {Name: "b", Kind: ast.BoolArg, Value: "true"}, {Name: "z", Kind: ast.NullArg}}}}}}})
	line := w.String()
	wantArgs := `.With(limit).With(toulmin.InSpec{Name: "max", Value: int64(3)}).With(toulmin.InSpec{Name: "opts", Value: map[string]any{"k": "v", "r": float64(-2.5), "b": true, "z": nil}})` +
		`.With(toulmin.InSpec{Name: "hash", Value: toulmin.CtxRef{Path: []string{"user", "hash"}}})`
	if !strings.Contains(line, wantArgs) || !strings.Contains(line, `.Grounds(`) || !strings.Contains(line, `"usage"`) {
		t.Fatalf("inherited bindings missing: %q", line)
	}
	if nodes["fits"].Var != "fits" {
		t.Fatalf("nodes = %+v", nodes)
	}
}
