//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseArgObject — parse the fields of a json-like argument object after its '{' up to the matching '}'
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseArgObject parses the body of a json-like argument object whose '{' the
// caller has already consumed: zero or more `name: value` fields (parseDoArg,
// whose value may itself be an object or array) joined by commas, then '}'.
// It returns the fields in source order (nil for an empty object) and the text
// after '}'. A missing ',' or '}' and a trailing comma are errors; whether an
// empty object, a duplicate name, or the nesting depth is allowed is decided by
// the caller (top-level blocks) or validate.
func parseArgObject(s string, at textAt, path string) ([]ast.DoArg, string, error) {
	if r, ok := strings.CutPrefix(trimStart(s), "}"); ok {
		return nil, r, nil
	}
	var args []ast.DoArg
	r := s
	for {
		a, r2, err := parseDoArg(r, at, path)
		if err != nil {
			return nil, "", err
		}
		args = append(args, a)
		r = trimStart(r2)
		if strings.HasPrefix(r, "}") {
			return args, r[1:], nil
		}
		if !strings.HasPrefix(r, ",") {
			return nil, "", errAt(path, at.line, diag.CodeArgBlock, "expected ',' or '}' in arguments, got %q", r)
		}
		r = r[1:]
	}
}
