//ff:func feature=tangdown type=parser control=selection
//ff:what renderDoArgValueKo — render an argument value as 맥락["키"]["키"], {이름: 값, …}, [값, …] or JSON scalar text
package ko

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderDoArgValueKo renders one do or rule argument value by kind: a ctx
// reference (renderCtxRefKo), an object (renderDoArgsKo), an array
// (renderArgArrayKo) or a JSON scalar (renderJSONScalarKo: string, number,
// true/false, null). A number that is not JSON number text, a second-level key on a non-ctx
// value, an object/array carrying a scalar Value, and an unknown kind have no
// surface form and are errors. It inverts parseDoArgValueKo.
func renderDoArgValueKo(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.CtxArg && a.Value == "judgments" && a.Sub != "":
		ref, err := renderCtxRefKo(a.Sub, a.Field)
		if err != nil {
			return "", err
		}
		return "판정" + ref[len("맥락"):], nil
	case a.Kind == ast.CtxArg:
		return renderCtxRefKo(a.Value, a.Sub)
	case a.Sub != "":
		return "", fmt.Errorf("ko: argument %q: a second-level key applies only to a ctx reference", a.Name)
	case a.Kind == ast.ObjectArg && a.Value == "":
		return renderDoArgsKo(a.Items)
	case a.Kind == ast.ArrayArg && a.Value == "":
		return renderArgArrayKo(a.Items)
	}
	if text, ok := renderJSONScalarKo(a); ok {
		return text, nil
	}
	return "", fmt.Errorf("ko: argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
}
