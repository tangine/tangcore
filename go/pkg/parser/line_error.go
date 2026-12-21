//ff:type feature=tangdown type=parser
//ff:what lineError — one coded parser diagnostic anchored at a 1-based source line
package parser

// lineError is one parser diagnostic: Msg at Line of Path, with its TGP
// diagnostic Code. It renders as "path:line: message" and carries Line so
// collected errors can be reported in source order.
type lineError struct {
	Path string
	Line int
	Code string
	Msg  string
}
