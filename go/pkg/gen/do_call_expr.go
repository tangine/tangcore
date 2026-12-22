//ff:func feature=tangdown type=codegen control=sequence
//ff:what doCallExpr — the Go call expression of a do/undo statement: fn(<ctx>, <backing>)
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"go/token"
	"strings"
)

// doCallExpr renders a do or undo statement's host call in the do signature
// func(tangine.Context, tangine.Backing) error: the function selector applied to
// the context expression ctx ("ctx" in a do body) and the statement's backing
// (doSpecsExpr — nil without arguments/outputs; ctx references as
// tangine.CtxRef, resolved against ctx when the host function reads them).
func doCallExpr(e ast.Exec, ctx string) string {
	// Hosts such as Yongol generate against virtual paths after separate validation.
	selector := refSelector(e.Func)
	if e.Func != nil && e.Func.Alias != "" {
		_, name, _ := strings.Cut(selector, ".")
		if !token.IsIdentifier(name) || !token.IsExported(name) {
			selector = goImportName(e.Func.Alias) + "." + goIdentExported(e.Func.Name)
		}
	}
	return selector + "(" + ctx + ", " + doSpecsExpr(e) + ")"
}
