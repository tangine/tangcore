//ff:func feature=tango type=validator control=sequence
//ff:what TestFuncAliasSites — every alias-qualified function call site, in document order, unqualified ones skipped
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestFuncAliasSites(t *testing.T) {
	doc := &ast.Document{
		Defs:  []ast.Definition{{Name: "d", SpecRef: &ast.Ref{Alias: "a", Name: "S"}, Line: 1}, {Name: "plain", SpecRef: &ast.Ref{Name: "S"}}, {Name: "none"}},
		Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Alias: "b", Name: "F"}, Line: 2}},
		Cases: []ast.Case{{Name: "c",
			Nodes: []ast.Node{{Name: "n", Using: &ast.Ref{Alias: "c", Name: "F"}, Line: 3}, {Name: "local", Using: &ast.Ref{Name: "F"}}, {Name: "bare"}},
			Execs: []ast.Exec{{Func: &ast.Ref{Alias: "d", Name: "F"}, Line: 4}, {Func: &ast.Ref{Name: "F"}}, {}},
		}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{{Func: &ast.Ref{Alias: "e", Name: "F"}, Line: 5}, {Func: &ast.Ref{Name: "F"}}, {}}}},
	}
	want := []aliasSite{
		{Alias: "a", At: ast.Span{Line: 1}, Owner: `definition "d"`},
		{Alias: "b", At: ast.Span{Line: 2}, Owner: `rule "r"`},
		{Alias: "c", At: ast.Span{Line: 3}, Owner: `case "c": node "n"`},
		{Alias: "d", At: ast.Span{Line: 4}, Owner: `case "c": exec`},
		{Alias: "e", At: ast.Span{Line: 5}, Owner: `provides "e"`},
	}
	if got := funcAliasSites(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}
