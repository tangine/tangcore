//ff:func feature=tango type=parser control=sequence
//ff:what parseDoArgValue — parse an argument value (parseDoArgKind) and record its source span as written
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// parseDoArgValue parses the value of one do or rule argument after leading
// spaces/tabs (parseDoArgKind) and sets its ValueSpan to the value as
// written — a whole ctx["a"]["b"], a quoted string, a number, a literal, or a
// whole {…} or […]. It returns the argument without its Name, and the rest.
func parseDoArgValue(s string, at textAt, path string) (ast.DoArg, string, error) {
	s = trimStart(s)
	a, rest, err := parseDoArgKind(s, at, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	a.ValueSpan = at.span(s, rest)
	return a, rest, nil
}
