//ff:func feature=cli type=model control=sequence
//ff:what TestUsageErrorUnwrap — usageError.Unwrap exposes the wrapped error
package tangocli

import (
	"errors"
	"testing"
)

func TestUsageErrorUnwrap(t *testing.T) {
	cause := errors.New("cause")
	u := &usageError{err: cause}
	if u.Unwrap() != cause || !errors.Is(u, cause) {
		t.Fatal("Unwrap did not expose the cause")
	}
}
