//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseArgArray — parse the elements of a json-like argument array after its '[' up to the matching ']'
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseArgArray parses the body of a json-like argument array whose '[' the
// caller has already consumed: zero or more values (parseDoArgValue, which may
// itself be an object or array) joined by commas, then ']'. It returns the
// elements in source order (Name "", nil for an empty array) and the text after
// ']'. A missing ',' or ']' and a trailing comma are errors; the nesting depth
// is checked by validate.
func parseArgArray(s string, at textAt, path string) ([]ast.DoArg, string, error) {
	if r, ok := strings.CutPrefix(trimStart(s), "]"); ok {
		return nil, r, nil
	}
	var items []ast.DoArg
	r := s
	for {
		a, r2, err := parseDoArgValue(r, at, path)
		if err != nil {
			return nil, "", err
		}
		items = append(items, a)
		r = trimStart(r2)
		if strings.HasPrefix(r, "]") {
			return items, r[1:], nil
		}
		if !strings.HasPrefix(r, ",") {
			return nil, "", errAt(path, at.line, diag.CodeArgBlock, "expected ',' or ']' in array value, got %q", r)
		}
		r = r[1:]
	}
}
