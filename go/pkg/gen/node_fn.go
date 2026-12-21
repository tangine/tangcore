//ff:func feature=tangdown type=codegen control=sequence
//ff:what nodeFn — the rule function identifier a case node registers
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// nodeFn resolves the rule function a case node registers: a using function
// (nodeUsing — the node's own, or its same-named tangdown:Rules entry's) is
// registered directly by its selector (refSelector), so the tangine engine
// memoizes it and traces carry its own name, an alias-qualified "checking" target is rendered as a cross-package call to the
// referenced package's exported "alias.Checking<Case>" rule func (alias as its
// Go import name, goImportName), an unqualified target as the "checking"
// wrapper of this document or — for a case another document of the same
// package declares (the package check vouches for it) — that document's
// "Checking<Case>" in the same Go package; with none of these the node's own
// name is a bare local identifier, which Go resolves to a package-level
// function of that name (hand-written, or a same-named tangdown:Rules entry
// codegen'd elsewhere).
func nodeFn(gc *genContext, n ast.Node) string {
	if ref := nodeUsing(gc, n); ref != nil {
		return refSelector(ref)
	}
	if n.Checking == nil {
		return goIdent(n.Name)
	}
	if n.Checking.Alias != "" {
		return goImportName(n.Checking.Alias) + ".Checking" + goIdentExported(n.Checking.Name)
	}
	if fn, ok := gc.CheckWrappers[n.Checking.Name]; ok {
		return fn
	}
	return "Checking" + goIdentExported(n.Checking.Name)
}
