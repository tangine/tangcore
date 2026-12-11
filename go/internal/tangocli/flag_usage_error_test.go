//ff:func feature=cli type=command control=sequence
//ff:what TestFlagUsageError — flagUsageError wraps a flag-parsing error as usageError, preserving the cause
package tangocli

import (
	"errors"
	"testing"
)

func TestFlagUsageError(t *testing.T) {
	cause := errors.New("unknown flag: --x")
	err := flagUsageError(nil, cause)
	var ue *usageError
	if !errors.As(err, &ue) || !errors.Is(err, cause) {
		t.Fatalf("err = %v (%T), want *usageError wrapping cause", err, err)
	}
	if err.Error() != cause.Error() {
		t.Errorf("message = %q, want %q", err.Error(), cause.Error())
	}
}
