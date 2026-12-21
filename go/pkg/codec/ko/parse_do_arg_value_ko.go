//ff:func feature=tangdown type=parser control=sequence
//ff:what parseDoArgValueKo — parse an argument value: 맥락["키"]["키"], {이름: 값, …}, [값, …], or a JSON scalar (encoding/json)
package ko

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// parseDoArgValueKo parses the value of one do or rule argument: a ctx
// reference 맥락["key"] or 맥락["key"]["sub"] (parseCtxRefKo), a json-like object
// {name: value, …} (parseArgObjectKo) or array [value, …] (parseArgArrayKo), or
// any JSON scalar — string, number, true/false, null — decoded by encoding/json
// (takeJSONScalarKo). Objects and arrays nest to any depth and may be empty here;
// depth limits are validate's job. It returns the argument
// without its Name, with the span of the value as written (end positions it
// as in parseArgObjectKo), and the rest.
func parseDoArgValueKo(s string, line, end int, path string) (ast.DoArg, string, error) {
	s = strings.TrimLeft(s, " \t")
	a, rest, err := doArgValueKo(s, line, end, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	a.ValueSpan = spanKo(line, end-len(s), end-len(rest))
	return a, rest, nil
}
