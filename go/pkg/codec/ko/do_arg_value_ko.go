//ff:func feature=tango type=parser control=selection
//ff:what doArgValueKo — reads the value of one do or rule argument by its first character (ctx reference, object, array or JSON scalar)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// doArgValueKo reads the argument value at the start of s (no leading
// blank): a ctx reference 맥락["key"] or 맥락["key"]["sub"] (parseCtxRefKo), a
// json-like object (parseArgObjectKo) or array (parseArgArrayKo), or a JSON
// scalar (takeJSONScalarKo). end positions nested arguments as in
// parseArgObjectKo. It returns the argument without Name and the rest.
func doArgValueKo(s string, line, end int, path string) (ast.DoArg, string, error) {
	switch {
	case strings.HasPrefix(s, "판정["), strings.HasPrefix(s, `맥락["judgments"][`):
		tail, ok := strings.CutPrefix(s, "판정")
		if !ok {
			tail = strings.TrimPrefix(s, `맥락["judgments"]`)
		}
		name, rest, valid := takeCtxIndexKo(tail)
		field := ""
		if valid && strings.HasPrefix(rest, "[") {
			field, rest, valid = takeCtxIndexKo(rest)
			valid = valid && (field == "verdict" || field == "results")
		}
		if !valid || name == "" || strings.HasPrefix(rest, "[") {
			return ast.DoArg{}, "", errAtKo(path, line, diag.CodeArgBlock, "invalid judgment reference %q", s)
		}
		return ast.DoArg{Kind: ast.CtxArg, Value: "judgments", Sub: name, Field: field}, rest, nil
	case strings.HasPrefix(s, "맥락["):
		key, sub, rest, err := parseCtxRefKo(s, line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "{"):
		items, rest, err := parseArgObjectKo(s, line, end, path)
		return ast.DoArg{Kind: ast.ObjectArg, Items: items}, rest, err
	case strings.HasPrefix(s, "["):
		items, rest, err := parseArgArrayKo(s, line, end, path)
		return ast.DoArg{Kind: ast.ArrayArg, Items: items}, rest, err
	default:
		return takeJSONScalarKo(s, line, path)
	}
}
