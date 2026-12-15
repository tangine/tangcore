//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseDoInputsKo — parse a do statement's argument block '{name: value, …} 로/으로' before the function ref
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoInputsKo parses the argument block of a do statement: a json-like
// object (parseArgObjectKo — values may nest objects and arrays), then 로/으로
// written attached to '}' or spaced. s must start (after spaces) with '{'. It
// returns the arguments in source order and the text after 로/으로, which must
// start the function ref. An empty top-level block '{}' and a missing 로/으로
// are errors; the closing 로/으로 cannot be omitted because it separates the
// arguments from the ref. Duplicate names are left to validate.
func parseDoInputsKo(s string, line int, path string) ([]ast.DoArg, string, error) {
	args, rest, err := parseArgObjectKo(s, line, 1+len(s), path)
	if err != nil {
		return nil, "", err
	}
	if len(args) == 0 {
		return nil, "", errAtKo(path, line, diag.CodeArgBlock, "empty do argument block {} (omit the block instead)")
	}
	rest = strings.TrimLeft(rest, " \t")
	for _, j := range []string{"으로", "로"} {
		if r, ok := strings.CutPrefix(rest, j); ok && (r == "" || r[0] == ' ' || r[0] == '\t' || r[0] == '`') {
			return args, r, nil
		}
	}
	return nil, "", errAtKo(path, line, diag.CodeArgBlock, "expected 로/으로 after do arguments, got %q", rest)
}
