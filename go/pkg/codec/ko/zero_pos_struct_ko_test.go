//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what zeroPosStructKo — test helper: zeroes a struct's Col/EndLine/EndCol and ast.Span fields and walks the rest
package ko

import (
	"reflect"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// zeroPosStructKo zeroes the column and span fields of the struct v (when
// settable) and walks its other fields (zeroPosValueKo).
func zeroPosStructKo(v reflect.Value) {
	for i := 0; i < v.NumField(); i++ {
		f, name := v.Field(i), v.Type().Field(i).Name
		switch {
		case !f.CanSet():
		case name == "Col" || name == "EndLine" || name == "EndCol" || f.Type() == reflect.TypeFor[ast.Span]():
			f.SetZero()
		default:
			zeroPosValueKo(f)
		}
	}
}
