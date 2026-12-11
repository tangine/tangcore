//ff:func feature=cli type=model control=sequence
//ff:what TestUsageErrorError — usageError.Error returns the wrapped message
package tangocli

import (
	"errors"
	"testing"
)

func TestUsageErrorError(t *testing.T) {
	u := &usageError{err: errors.New("accepts 1 arg(s), received 0")}
	if got := u.Error(); got != "accepts 1 arg(s), received 0" {
		t.Errorf("Error() = %q", got)
	}
}
