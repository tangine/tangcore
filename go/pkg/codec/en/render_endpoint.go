//ff:func feature=tangdown type=parser control=sequence
//ff:what renderEndpoint — render an endpoint declaration head (`provides `X``)
package en

import "github.com/tangine/tangcore/go/pkg/ast"

// renderEndpoint renders a tangdown:Provides entry's declaration head back to
// "provides `<name>`" (its Require/do body items render as separate
// StmtBlocks). It is the inverse of the parser's parseEndpointItem head.
func renderEndpoint(e ast.Endpoint) string {
	return "provides `" + e.Name + "`"
}
