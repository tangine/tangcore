//ff:func feature=tango type=parser control=selection
//ff:what renderJSONScalarKo — render a string/number/bool/null argument as its JSON text (encoding/json)
package ko

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderJSONScalarKo renders a scalar argument value as standard JSON text: a
// string through encoding/json (standard escapes, HTML characters left as is),
// a number as its JSON number text (it must be one — json.Number validity),
// true/false as written, and null. It reports false for any other kind or a
// value with no JSON form.
func renderJSONScalarKo(a ast.DoArg) (string, bool) {
	switch a.Kind {
	case ast.StringArg:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(a.Value) // a Go string always encodes
		return strings.TrimSuffix(buf.String(), "\n"), true
	case ast.NumberArg:
		var n json.Number
		return a.Value, a.Value != "" && json.Unmarshal([]byte(a.Value), &n) == nil && string(n) == a.Value
	case ast.BoolArg:
		return a.Value, a.Value == "true" || a.Value == "false"
	case ast.NullArg:
		return "null", a.Value == ""
	default:
		return "", false
	}
}
