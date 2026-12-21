//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDoCondAliasErr — no alias / undeclared alias / unread package / known case are clean; Go alias is TGV-028; missing case is TGV-009
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDoCondAliasErr(t *testing.T) {
	declared := map[string]bool{"adm": true, "gopkg": true, "broken": true}
	tangdownCases := map[string]map[string]bool{"adm": {"can manage": true}, "broken": nil}
	do := func(alias, node string) ownedExec {
		return ownedExec{Owner: `provides "e"`, Exec: ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: node, NodeAlias: alias, Line: 2}}
	}
	for _, o := range []ownedExec{do("", "c"), do("gone", "c"), do("broken", "c"), do("adm", "can manage")} {
		if err := doCondAliasErr("x.md", o, declared, tangdownCases); err != nil {
			t.Errorf("%+v: unexpected %v", o.Exec, err)
		}
	}
	for _, tc := range []struct {
		o    ownedExec
		code string
	}{
		{do("gopkg", "c"), diag.CodeRefKind},
		{do("adm", "nope"), diag.CodeMissingCase},
	} {
		err := doCondAliasErr("x.md", tc.o, declared, tangdownCases)
		if d, ok := err.(diag.Diagnostic); !ok || d.Code != tc.code {
			t.Errorf("%+v: got %v, want %s", tc.o.Exec, err, tc.code)
		}
	}
}
