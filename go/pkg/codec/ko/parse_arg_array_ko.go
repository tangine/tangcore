//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseArgArrayKo — parse a json-like argument array '[value, …]' (possibly empty)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseArgArrayKo parses an argument array at the start of s (after
// spaces/tabs), which must start with '[': zero or more values
// (parseDoArgValueKo, each with Name "") joined by commas, then ']'. It returns
// the elements in source order (nil for '[]') and the text after ']'. A missing
// ',' or ']' is an error; depth limits are left to validate. end positions the
// elements as in parseArgObjectKo.
func parseArgArrayKo(s string, line, end int, path string) ([]ast.DoArg, string, error) {
	rest := strings.TrimLeft(strings.TrimPrefix(strings.TrimLeft(s, " \t"), "["), " \t")
	var items []ast.DoArg
	for !strings.HasPrefix(rest, "]") {
		sep := len(items) > 0
		if sep && !strings.HasPrefix(rest, ",") {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "expected ',' or ']' in an argument array, got %q", rest)
		}
		if sep {
			rest = rest[1:]
		}
		a, r, err := parseDoArgValueKo(rest, line, end, path)
		if err != nil {
			return nil, "", err
		}
		items = append(items, a)
		rest = strings.TrimLeft(r, " \t")
	}
	return items, rest[1:], nil
}
