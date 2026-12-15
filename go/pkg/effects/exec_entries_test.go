//ff:func feature=tango type=analyzer control=sequence
//ff:what TestExecEntries — one entry per do statement in source order; other kinds skipped; an alias-qualified case is alias.case; empty gives a non-nil slice
package effects

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestExecEntries(t *testing.T) {
	if got := execEntries("o", nil); got == nil || len(got) != 0 {
		t.Fatalf("execEntries(nil) = %#v, want empty non-nil slice", got)
	}
	got := execEntries("o", []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "b"}, Node: "y", Unless: true},
		{Kind: ast.RunExec, Case: "y"},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}, Once: true},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "c"}, Node: "z", NodeAlias: "adm"},
	})
	want := []Entry{
		{Owner: "o", Func: ast.Ref{Name: "b"}, Case: "y", Unless: true},
		{Owner: "o", Func: ast.Ref{Name: "a"}, Once: true},
		{Owner: "o", Func: ast.Ref{Name: "c"}, Case: "adm.z"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("execEntries = %+v, want %+v", got, want)
	}
}
