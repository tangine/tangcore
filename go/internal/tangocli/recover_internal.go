//ff:func feature=cli type=command control=sequence
//ff:what recoverInternal — deferred by Execute: turn a panic into an "internal error" report and exit code 3
package tangocli

import (
	"fmt"
	"io"
	"runtime/debug"
)

// recoverInternal must be deferred directly by Execute. A panic anywhere below
// the command tree is a tango bug, never an input diagnosis: it is reported on
// w as "tango: internal error" with the stack (for the bug report) and *code
// is set to 3, so it cannot be mistaken for a usage error (2) — the Go
// runtime's own exit status for an unrecovered panic.
func recoverInternal(w io.Writer, code *int) {
	r := recover()
	if r == nil {
		return
	}
	fmt.Fprintf(w, "tango: internal error (please report this bug): %v\n%s", r, debug.Stack())
	*code = 3
}
