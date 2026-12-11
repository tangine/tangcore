//ff:func feature=tango type=engine control=sequence
//ff:what Review — escalates a failed-compensation pass to a human-review error and logs it
package tango

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Review builds a *ReviewError from the original failure (cause) and the
// compensation failure (comp), logs it to stderr (spec: never fail silently),
// and returns it. ctx is accepted for parity with the rest of the runtime API
// and future audit-logging hooks.
func Review(ctx toulmin.Context, cause, comp error) error {
	err := &ReviewError{Cause: cause, Compensate: comp}
	fmt.Fprintln(os.Stderr, "tango:", err.Error())
	return err
}
