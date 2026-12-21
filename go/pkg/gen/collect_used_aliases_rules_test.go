//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCollectUsedAliasesRules — host rule aliases are collected; bare host refs are not
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCollectUsedAliasesRules(t *testing.T) {
	used := collectUsedAliases(&ast.Document{Rules: []ast.InlineRule{
		{Name: "a", Using: &ast.Ref{Alias: "ratchet", Name: "f"}},
		{Name: "b", Using: &ast.Ref{Name: "local"}},
		{Name: "c"},
	}})
	if len(used) != 1 || !used["ratchet"] {
		t.Fatalf("used = %v, want only ratchet", used)
	}
}
