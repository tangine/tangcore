//ff:func feature=tangdown type=validator control=sequence
//ff:what TestBodyExecs — provides body statements first, then internal body statements, each with its owner prefix, in source order
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBodyExecs(t *testing.T) {
	a := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}, Line: 3}
	b := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "b"}, Node: "c", Line: 4}
	c := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "c"}, Line: 8}
	doc := &ast.Document{
		Internals: []ast.Internal{{Line: 7, Execs: []ast.Exec{c}}},
		Provides:  []ast.Endpoint{{Name: "p", Execs: []ast.Exec{a, b}}, {Name: "empty"}},
	}
	want := []ownedExec{{`provides "p"`, a}, {`provides "p"`, b}, {"internal line 7", c}}
	if got := bodyExecs(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("bodyExecs = %+v, want %+v", got, want)
	}
	if got := bodyExecs(&ast.Document{}); len(got) != 0 {
		t.Fatalf("bodyExecs(empty) = %+v", got)
	}
}
