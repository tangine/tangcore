//ff:func feature=tango type=parser control=sequence
//ff:what parseDoWith — parse a do edge's optional argument clause 'with {name: value, …}'
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDoWith parses the optional argument clause of a do edge: the keyword
// "with" followed by a json-like object '{' name: value, … '}'
// (parseArgObject; values may nest objects and arrays). Without "with" it
// returns nil and rest unchanged. A missing '{' and an empty top-level block
// are errors. Duplicate names and nesting depth are left to validate.
func parseDoWith(rest string, at textAt, path string) ([]ast.DoArg, string, error) {
	r, ok := takeKeyword(rest, "with")
	if !ok {
		return nil, rest, nil
	}
	r, ok = strings.CutPrefix(trimStart(r), "{")
	if !ok {
		return nil, "", errAt(path, at.line, diag.CodeArgBlock, "expected '{' after 'with' in do edge, got %q", r)
	}
	args, r, err := parseArgObject(r, at, path)
	if err != nil {
		return nil, "", err
	}
	if len(args) == 0 {
		return nil, "", errAt(path, at.line, diag.CodeArgBlock, "empty argument block 'with {}' is not allowed")
	}
	return args, r, nil
}
