//ff:func feature=tango type=validator control=sequence
//ff:what TestRuleArgNestedCtx — a rule argument block takes ctx references anywhere, nested objects and arrays included
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRuleArgNestedCtx(t *testing.T) {
	ctx := func(k, s string) ast.DoArg { return ast.DoArg{Kind: ast.CtxArg, Value: k, Sub: s} }
	named := func(n string, a ast.DoArg) ast.DoArg { a.Name = n; return a }
	args := []ast.DoArg{
		named("password-hash", ctx("user", "password-hash")),
		{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{named("id", ctx("u", "id"))}},
		{Name: "items", Kind: ast.ArrayArg, Items: []ast.DoArg{
			{Kind: ast.ObjectArg, Items: []ast.DoArg{named("a", ctx("x", ""))}},
			ctx("y", "z"),
		}},
	}
	doc := &ast.Document{Path: "r.md", Package: "p", Subject: "r",
		Sees:  []ast.See{{Alias: "auth", Package: "app/auth", Line: 1}},
		Rules: []ast.InlineRule{{Name: "ok", Using: &ast.Ref{Alias: "auth", Name: "Verify"}, Args: args, Line: 2}},
		Cases: []ast.Case{{Name: "c", Line: 3, Nodes: []ast.Node{{Name: "ok", Role: ast.GeneralRule, Line: 4}}}},
	}
	if err := Validate(doc); err != nil {
		t.Fatalf("nested ctx references in a rule argument block: %v", err)
	}
}
