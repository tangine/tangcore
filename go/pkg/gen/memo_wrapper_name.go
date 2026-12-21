//ff:func feature=tangdown type=codegen control=sequence
//ff:what memoWrapperName — the Go name of a using function's memo wrapper (tangdownRule + alias + function)

//go:build ignore

package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// memoWrapperName returns the name of the memo wrapper (renderMemoWrapper) of
// using function ref: "tangdownRule" followed by the exported forms of the alias
// (none for a same-package function) and the function name, e.g.
// tangdownRuleAuthVerifyPassword for `auth`.`VerifyPassword`. The tangdown prefix
// keeps it apart from identifiers gen derives from document names.
func memoWrapperName(ref *ast.Ref) string {
	name := "tangdownRule"
	if ref.Alias != "" {
		name += goIdentExported(ref.Alias)
	}
	return name + goIdentExported(ref.Name)
}
