//ff:func feature=tangdown type=parser control=sequence
//ff:what renderCase — render a case declaration head (`in case of `X``)
package en

import "github.com/tangine/tangcore/go/pkg/ast"

// renderCase renders a tangdown:Cases entry's declaration head back to
// "in case of `<name>`" (its Require/Node/Attack/Exec body items render as
// separate StmtBlocks). It is the inverse of the parser's parseCaseItem head.
func renderCase(c ast.Case) string {
	return "in case of `" + c.Name + "`"
}
