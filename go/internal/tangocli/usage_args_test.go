//ff:func feature=cli type=command control=sequence
//ff:what TestUsageArgs — usageArgs passes valid args through and wraps a validator failure as usageError
package tangocli

import (
	"errors"
	"testing"

	"github.com/spf13/cobra"
)

func TestUsageArgs(t *testing.T) {
	fn := usageArgs(cobra.ExactArgs(1))
	cmd := &cobra.Command{Use: "x"}
	if err := fn(cmd, []string{"a"}); err != nil {
		t.Fatalf("valid args: %v", err)
	}
	err := fn(cmd, nil)
	var ue *usageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want *usageError", err, err)
	}
}
