//ff:func feature=tangdown type=parser control=sequence
//ff:what zeroPosKo — test helper: zeroes the column and span fields of an AST value in place (Line is kept)
package ko

import "reflect"

// zeroPosKo zeroes, in the value p points to and everything it reaches, the
// position fields added for columns — Col, EndLine, EndCol and every
// ast.Span — so a test comparing parsed ASTs to written-out ones checks the
// content (and Line) while the positions are checked by their own tests.
func zeroPosKo(p any) {
	zeroPosValueKo(reflect.ValueOf(p))
}
