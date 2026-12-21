//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what bindingReads — hide the local item and include the enclosing collection
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

func bindingReads(reads []ctxRead, loop ast.Iteration) []ctxRead {
	out := []ctxRead{{Key: loop.List, Via: loop.Mode + " collection"}}
	for _, r := range reads {
		if r.Key != loop.Item {
			out = append(out, r)
		}
	}
	return out
}
