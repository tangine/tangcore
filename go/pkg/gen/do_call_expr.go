//ff:func feature=tango type=codegen control=sequence
//ff:what doCallExpr — the Go call expression of a do/undo statement: fn(<ctx>, <backing>)
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// doCallExpr renders a do or undo statement's host call in the do signature
// func(toulmin.Context, toulmin.Backing) error: the function selector applied to
// the context expression ctx ("ctx" in a do body) and the statement's backing
// (doSpecsExpr — nil without arguments/outputs; ctx references as
// toulmin.CtxRef, resolved against ctx when the host function reads them).
func doCallExpr(e ast.Exec, ctx string) string {
	return refSelector(e.Func) + "(" + ctx + ", " + doSpecsExpr(e) + ")"
}
