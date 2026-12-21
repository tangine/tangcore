//ff:func feature=tangdown type=parser control=selection
//ff:what renderDoArgValue — render an argument value as ctx["key"]["sub"], {…} object, […] array, or JSON scalar text
package en

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderDoArgValue renders one do or rule argument value by kind: a json-like
// object (renderArgObject) or array (renderArgArray) from Items, a ctx
// reference (renderCtxRef), or a JSON scalar (renderJSONScalar: string, number,
// true/false, null). Items on a scalar, a second-level key on a non-ctx value, a
// number that is not JSON number text, and an unknown kind have no surface form
// and are errors. It inverts parser.parseDoArgValue.
func renderDoArgValue(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.ObjectArg && a.Value == "" && a.Sub == "":
		return renderArgObject(a.Items)
	case a.Kind == ast.ArrayArg && a.Value == "" && a.Sub == "":
		return renderArgArray(a.Items)
	case len(a.Items) > 0:
		return "", fmt.Errorf("en: do argument %q: items apply only to an object or array value", a.Name)
	case a.Kind == ast.CtxArg && a.Value == "judgments" && a.Sub != "":
		ref, err := renderCtxRef(a.Sub, a.Field)
		if err != nil {
			return "", err
		}
		return "judgments" + ref[len("ctx"):], nil
	case a.Kind == ast.CtxArg:
		return renderCtxRef(a.Value, a.Sub)
	case a.Sub != "":
		return "", fmt.Errorf("en: do argument %q: a second-level key applies only to a ctx reference", a.Name)
	}
	if text, ok := renderJSONScalar(a); ok {
		return text, nil
	}
	return "", fmt.Errorf("en: do argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
}
