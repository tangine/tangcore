//ff:func feature=tangdown type=parser control=sequence
//ff:what parseRefAt — parseRef that also records the reference's source span (the whole `alias`.`name` as written)
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseRefAt parses a FUNC_REF or CASE_REF like parseRef and sets its Span to
// the reference as written, backticks included; s must be a suffix of the
// item text at locates.
func parseRefAt(s string, at textAt) (ast.Ref, string, bool) {
	from := trimStart(s)
	ref, rest, ok := parseRef(s)
	if ok {
		ref.Span = at.span(from, rest)
	}
	return ref, rest, ok
}
