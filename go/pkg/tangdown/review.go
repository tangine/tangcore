//ff:func feature=tangdown type=engine control=sequence
//ff:what Review — escalates a failed-compensation pass to a human-review error and logs it
package tangdown

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Review builds a *ReviewError from the original failure (cause) and the
// compensation failure (comp), logs it to stderr (spec: never fail silently),
// and returns it. ctx is accepted for parity with the rest of the runtime API
// and future audit-logging hooks.
func Review(ctx tangine.Context, cause, comp error) error {
	err := &ReviewError{Cause: cause, Compensate: comp}
	fmt.Fprintln(os.Stderr, "tangdown:", err.Error())
	return err
}
