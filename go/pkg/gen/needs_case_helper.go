//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what needsCaseHelper — reports whether the file needs the shared tangdownCaseVerdict helper
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// needsCaseHelper reports whether the generated file needs the shared
// tangdownCaseVerdict helper. Every case emits an exported rule func
// (buildCheckingWrappers) that judges the case through this helper, so any
// document with at least one case needs it; the do bodies' case judgments and
// an Internal "every ... until" clause judge through it too (and name a case).
func needsCaseHelper(doc *ast.Document) bool {
	if len(doc.Systems) > 0 || len(doc.Cases) > 0 {
		return true
	}
	for _, in := range doc.Internals {
		if in.Until != "" {
			return true
		}
	}
	return false
}
