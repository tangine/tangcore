//ff:func feature=tango type=codegen control=iteration dimension=1 pattern=recursive
//ff:what hasNestedCtxRef — reports whether a ctx reference sits inside an argument's object/array value

//go:build ignore

package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// hasNestedCtxRef reports whether any element or field of a's object/array
// value (at any depth) is a ctx reference. A top-level ctx reference (a
// itself) does not count: it is an InSpec Path toulmin reads; a nested one is
// read by generated code (tangoCtxArg).
func hasNestedCtxRef(a ast.DoArg) bool {
	for _, it := range a.Items {
		if it.Kind == ast.CtxArg || hasNestedCtxRef(it) {
			return true
		}
	}
	return false
}
