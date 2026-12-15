//ff:func feature=tango type=codegen control=sequence
//ff:what memoWrapperName — the Go name of a using function's memo wrapper (tangoRule + alias + function)

//go:build ignore

package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// memoWrapperName returns the name of the memo wrapper (renderMemoWrapper) of
// using function ref: "tangoRule" followed by the exported forms of the alias
// (none for a same-package function) and the function name, e.g.
// tangoRuleAuthVerifyPassword for `auth`.`VerifyPassword`. The tango prefix
// keeps it apart from identifiers gen derives from document names.
func memoWrapperName(ref *ast.Ref) string {
	name := "tangoRule"
	if ref.Alias != "" {
		name += goIdentExported(ref.Alias)
	}
	return name + goIdentExported(ref.Name)
}
