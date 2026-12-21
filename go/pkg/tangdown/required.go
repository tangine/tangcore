//ff:func feature=tangdown type=engine control=iteration dimension=1
//ff:what Required — verifies that every named context field is present and non-nil
package tangdown

import (
	"errors"
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// ErrRequired is returned (wrapped) when a required context field is missing or nil.
var ErrRequired = errors.New("tangdown: required field missing")

// Required checks that every field in fields is present in ctx and non-nil.
// It returns the first missing field wrapped in ErrRequired, or nil if all are present.
func Required(ctx tangine.Context, fields ...string) error {
	for _, f := range fields {
		v, ok := ctx.Get(f)
		if !ok || v == nil {
			return fmt.Errorf("%w: %s", ErrRequired, f)
		}
	}
	return nil
}
