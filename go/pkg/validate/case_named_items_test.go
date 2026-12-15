//ff:func feature=tango type=util control=sequence
//ff:what TestCaseNamedItems — case, requires, nodes with refs / with / grounds, exec function refs
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCaseNamedItems(t *testing.T) {
	c := ast.Case{
		Name: "c", Line: 1,
		Requires: []ast.Require{{Field: "f", Line: 2}},
		Nodes:    []ast.Node{{Name: "n", Line: 3, Using: &ast.Ref{Name: "u"}, Checking: &ast.Ref{Name: "k"}, With: []string{"w"}, Grounds: []string{"g"}}},
		Execs:    []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "act"}, Line: 4}, {Kind: ast.RunExec, Case: "d", Line: 5}},
	}
	want := []namedItem{{"case name", "c", ast.Span{Line: 1}}, {"required field", "f", ast.Span{Line: 2}}, {"node name", "n", ast.Span{Line: 3}}, {"function reference", "u", ast.Span{Line: 3}},
		{"checking reference", "k", ast.Span{Line: 3}}, {"with term", "w", ast.Span{Line: 3}}, {"grounds name", "g", ast.Span{Line: 3}}, {"function reference", "act", ast.Span{Line: 4}}}
	if got := caseNamedItems(c); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
