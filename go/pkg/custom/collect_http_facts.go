//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what collectHTTPFacts — collect direct package calls and status constructors per Go function.
package custom

import (
	"go/ast"
	"strconv"
)

func collectHTTPFacts(f goFile, local bool, edges map[string][]string, status map[string]bool) {
	alias := ""
	for _, imp := range f.ast.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path != tangstdModule+"/pkg/errors" {
			continue
		}
		alias = "errors"
		if imp.Name != nil {
			alias = imp.Name.Name
		}
	}
	for _, decl := range f.ast.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		vars := map[string]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
					edges[name] = append(edges[name], id.Name)
				}
			}
			if assignedHTTPStatus(n, alias, local, vars) || httpStatusNode(n, alias, local) {
				status[name] = true
			}
			return true
		})
	}
}
