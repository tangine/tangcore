//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseArgObjectKo — parse a json-like argument object '{name: value, …}' (possibly empty)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseArgObjectKo parses an argument object at the start of s (after
// spaces/tabs), which must start with '{': zero or more `name: value` fields
// (parseDoArgKo — the name follows takeNameWordKo, kebab-case allowed) joined by
// commas, then '}'. It returns the fields in source order (nil for '{}') and the
// text after '}'. A missing ',' or '}' is an error; duplicate names and depth
// limits are left to validate. end is the source column just past the text s
// is a suffix of, so a suffix r of it starts at column end-len(r): the
// arguments get their spans from it.
func parseArgObjectKo(s string, line, end int, path string) ([]ast.DoArg, string, error) {
	rest := strings.TrimLeft(strings.TrimPrefix(strings.TrimLeft(s, " \t"), "{"), " \t")
	var items []ast.DoArg
	for !strings.HasPrefix(rest, "}") {
		sep := len(items) > 0
		if sep && !strings.HasPrefix(rest, ",") {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "expected ',' or '}' in arguments, got %q", rest)
		}
		if sep {
			rest = rest[1:]
		}
		a, r, err := parseDoArgKo(rest, line, end, path)
		if err != nil {
			return nil, "", err
		}
		items = append(items, a)
		rest = strings.TrimLeft(r, " \t")
	}
	return items, rest[1:], nil
}
