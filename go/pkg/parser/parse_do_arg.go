//ff:func feature=tango type=parser control=sequence
//ff:what parseDoArg — parse one do argument 'name: value'
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDoArg parses one named do argument at the start of s: an unquoted name
// (takeNameWord), ':', and a value (parseDoArgValue). It returns the argument
// and the text after its value.
func parseDoArg(s string, at textAt, path string) (ast.DoArg, string, error) {
	from := trimStart(s)
	name, rest, ok := takeNameWord(s)
	if !ok {
		return ast.DoArg{}, "", errAt(path, at.line, diag.CodeArgBlock, "expected argument name in do arguments: %q", s)
	}
	rest, ok = strings.CutPrefix(trimStart(rest), ":")
	if !ok {
		return ast.DoArg{}, "", errAt(path, at.line, diag.CodeArgBlock, "expected ':' after do argument name %q", name)
	}
	a, rest, err := parseDoArgValue(rest, at, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	a.Name, a.NameSpan = name, at.span(from, from[len(name):])
	return a, rest, nil
}
