//ff:func feature=tango type=parser control=selection
//ff:what takeJSONScalarKo — decode one leading JSON scalar (string, number, true/false, null) with encoding/json
package ko

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// takeJSONScalarKo decodes the JSON scalar at the start of s with encoding/json
// (UseNumber, so a number keeps its text): a string (standard escapes) becomes
// a StringArg holding the decoded text, a number a NumberArg holding the JSON
// number text (int64 or float64 is decided at gen time), true/false a BoolArg
// and null a NullArg. It returns the argument and the rest after the scalar; a
// malformed literal is an error. An object or array start is not a scalar and
// is reported as an error too (callers route '{' and '[' elsewhere).
func takeJSONScalarKo(s string, line int, path string) (ast.DoArg, string, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return ast.DoArg{}, "", errAtKo(path, line, diag.CodeArgBlock, "invalid argument value %q: %v", s, err)
	}
	rest := s[dec.InputOffset():]
	switch v := tok.(type) {
	case string:
		return ast.DoArg{Kind: ast.StringArg, Value: v}, rest, nil
	case json.Number:
		return ast.DoArg{Kind: ast.NumberArg, Value: string(v)}, rest, nil
	case bool:
		return ast.DoArg{Kind: ast.BoolArg, Value: strconv.FormatBool(v)}, rest, nil
	case nil:
		return ast.DoArg{Kind: ast.NullArg}, rest, nil
	default:
		return ast.DoArg{}, "", errAtKo(path, line, diag.CodeArgBlock, "invalid argument value %q: not a JSON scalar", s)
	}
}
