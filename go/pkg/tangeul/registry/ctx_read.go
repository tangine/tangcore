//ff:type feature=tango type=model
//ff:what ctxRead — one context key a body step reads: the key, what reads it and where
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// ctxRead is one context key read by a body step: Key is the top-level key
// (맥락["k"] and 맥락["k"]["s"] both read "k"), Via says what reads it for the
// message (a do argument, or a rule of the condition case) and At is where
// it is written (the argument value; zero for a case read, which the body
// places at the do's condition).
type ctxRead struct {
	Key string
	Via string
	At  ast.Span
}
