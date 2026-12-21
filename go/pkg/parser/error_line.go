//ff:func feature=tangdown type=parser control=sequence
//ff:what errorLine — the source line of a parser diagnostic (0 when it has none)
package parser

import "errors"

// errorLine returns the line a *lineError points at, or 0 for any other
// error so it sorts first.
func errorLine(err error) int {
	var le *lineError
	if errors.As(err, &le) {
		return le.Line
	}
	return 0
}
