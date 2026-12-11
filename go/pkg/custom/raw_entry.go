//ff:type feature=custom type=model
//ff:what rawEntry — 정적으로 읽은 FuncEntry 리터럴 하나(Fn 식·Usage 원문)
package custom

import "go/ast"

// rawEntry is one FuncEntry literal as read from the source: the Fn
// expression (nil when omitted) and the Usage string ("" when omitted).
type rawEntry struct {
	fn    ast.Expr
	usage string
}
