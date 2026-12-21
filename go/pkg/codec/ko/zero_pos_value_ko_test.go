//ff:func feature=tangdown type=parser control=selection
//ff:what zeroPosValueKo — test helper: zeroPosKo's walk over one reflect.Value
package ko

import "reflect"

// zeroPosValueKo is zeroPosKo's walk over v.
func zeroPosValueKo(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			zeroPosValueKo(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			zeroPosValueKo(v.Index(i))
		}
	case reflect.Struct:
		zeroPosStructKo(v)
	}
}
