//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCollectMemoWrappers — one wrapper per distinct using selector across cases; colliding names get a numeric suffix

//go:build ignore

package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCollectMemoWrappers(t *testing.T) {
	doc := &ast.Document{Cases: []ast.Case{
		{Name: "a", Nodes: []ast.Node{
			{Name: "x", Using: &ast.Ref{Alias: "auth", Name: "Verify"}},
			{Name: "plain"},
			{Name: "y", Using: &ast.Ref{Name: "authVerify"}},
		}},
		{Name: "b", Nodes: []ast.Node{
			{Name: "x2", Using: &ast.Ref{Alias: "auth", Name: "Verify"}},
			{Name: "bound"},
		}},
	}}
	gc := &genContext{Doc: doc, Rules: map[string]ast.InlineRule{"bound": {Name: "bound", Using: &ast.Ref{Alias: "pw", Name: "Check"}}}}
	want := map[string]string{
		"auth.Verify": "tangdownRuleAuthVerify",
		"authVerify":  "tangdownRuleAuthVerify2",
		"pw.Check":    "tangdownRulePwCheck",
	}
	if got := collectMemoWrappers(gc); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := collectMemoWrappers(&genContext{Doc: &ast.Document{}}); len(got) != 0 {
		t.Errorf("no cases: got %v", got)
	}
}
