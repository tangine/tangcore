//ff:func feature=tangdown type=codegen control=sequence
//ff:what doCallExpr — the Go call expression of a do/undo statement: fn(<ctx>, <backing>)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// doCallExpr renders a do or undo statement's host call in the do signature
// func(tangine.Context, tangine.Backing) error: the function selector applied to
// the context expression ctx ("ctx" in a do body) and the statement's backing
// (doSpecsExpr — nil without arguments/outputs; ctx references as
// tangine.CtxRef, resolved against ctx when the host function reads them).
func doCallExpr(e ast.Exec, ctx string) string {
	return refSelector(e.Func) + "(" + ctx + ", " + doSpecsExpr(e) + ")"
}
