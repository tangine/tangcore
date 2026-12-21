//ff:func feature=tangdown type=parser control=sequence
//ff:what errorLineKo — the source line of a KO diagnostic (0 when it carries none)
package ko

import "errors"

// errorLineKo returns the line of a *posErrorKo diagnostic, or 0 for any other
// error, so collected diagnostics can be ordered by source position.
func errorLineKo(err error) int {
	var pe *posErrorKo
	if errors.As(err, &pe) {
		return pe.Line
	}
	return 0
}
