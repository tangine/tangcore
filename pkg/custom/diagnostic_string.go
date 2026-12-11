//ff:func feature=custom type=util control=sequence
//ff:what Diagnostic.String — "file:line:col: CODE [level]: message" 꼴로 쓴다
package custom

import "fmt"

// String renders the diagnostic as "file:line:col: CODE [level]: message".
// Unknown line or column print as 0. Phase, Advice and Basis are left out.
func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: %s [%s]: %s", d.File, d.Line, d.Col, d.Code, d.Level, d.Message)
}
