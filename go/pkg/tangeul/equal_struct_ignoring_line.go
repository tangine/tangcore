//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what equalStructIgnoringLine — field-wise struct equality that skips every source-position field (Line, Col, EndLine, EndCol, ast.Span)
package tangeul

import (
	"reflect"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// equalStructIgnoringLine compares two structs of identical type field by field,
// skipping the source-position fields — those named Line, Col, EndLine or
// EndCol, and every ast.Span — and recursing through equalIgnoringLine for
// the rest.
func equalStructIgnoringLine(x, y reflect.Value) bool {
	for i := 0; i < x.NumField(); i++ {
		f := x.Type().Field(i)
		if positionFields[f.Name] || f.Type == reflect.TypeFor[ast.Span]() {
			continue
		}
		if !equalIgnoringLine(x.Field(i), y.Field(i)) {
			return false
		}
	}
	return true
}
