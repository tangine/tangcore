//ff:func feature=tango type=parser control=sequence
//ff:what textAt.span — the source span of a token, given the item-text suffixes starting at it and right after it
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// span returns the span of the token between from (the suffix of the item
// text that starts at the token) and to (the suffix right after it): its
// columns are the item's column plus the bytes before each suffix. Both must
// be suffixes of the item text. A textAt without a column gives the zero Span.
func (a textAt) span(from, to string) ast.Span {
	if a.col == 0 {
		return ast.Span{}
	}
	return ast.Span{Line: a.line, Col: a.col + a.n - len(from), EndLine: a.line, EndCol: a.col + a.n - len(to)}
}
