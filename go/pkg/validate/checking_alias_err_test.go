//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestCheckingAliasErr — every branch: no clause, unqualified, undeclared, Go alias, unreadable package, present and missing case
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestCheckingAliasErr(t *testing.T) {
	declared := map[string]bool{"go": true, "t": true, "u": true}
	tangdown := map[string]map[string]bool{"t": {"x": true}, "u": nil}
	tests := []struct {
		name string
		ref  *ast.Ref
		want string
	}{
		{"no checking clause", nil, ""},
		{"unqualified", &ast.Ref{Name: "x"}, ""},
		{"undeclared alias", &ast.Ref{Alias: "z", Name: "x"}, ""},
		{"Go package alias", &ast.Ref{Alias: "go", Name: "x"}, diag.CodeRefKind},
		{"unreadable TANGDOWN package", &ast.Ref{Alias: "u", Name: "x"}, ""},
		{"present case", &ast.Ref{Alias: "t", Name: "x"}, ""},
		{"missing case", &ast.Ref{Alias: "t", Name: "y"}, diag.CodeMissingCase},
	}
	for _, tt := range tests {
		err := checkingAliasErr("a.md", "c", ast.Node{Name: "n", Checking: tt.ref, Line: 4}, declared, tangdown)
		got := ""
		if err != nil {
			got = err.(diag.Diagnostic).Code
		}
		if got != tt.want {
			t.Errorf("%s: got %q (%v), want %q", tt.name, got, err, tt.want)
		}
	}
}
