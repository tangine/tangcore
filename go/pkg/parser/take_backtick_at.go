//ff:func feature=tango type=parser control=sequence
//ff:what takeBacktickAt — takeBacktick that also returns the name's source span (backticks included)
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// takeBacktickAt consumes a leading backtick name like takeBacktick and also
// returns its span, backticks included; s must be a suffix of the item text
// at locates.
func takeBacktickAt(s string, at textAt) (name, rest string, span ast.Span, ok bool) {
	from := trimStart(s)
	name, rest, ok = takeBacktick(s)
	if !ok {
		return "", rest, ast.Span{}, false
	}
	return name, rest, at.span(from, rest), true
}
