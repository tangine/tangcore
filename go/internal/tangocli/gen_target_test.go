//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestGenTarget — genTarget accepts go and refuses a missing flag, an empty and an unknown target
package tangocli

import (
	"testing"

	"github.com/spf13/cobra"
)

// TestGenTarget covers every branch of genTarget.
func TestGenTarget(t *testing.T) {
	if _, err := genTarget(&cobra.Command{}); err == nil {
		t.Error("no target flag: err = nil")
	}
	for _, c := range []struct {
		target string
		ok     bool
	}{{"go", true}, {"", false}, {"rust", false}} {
		cmd := &cobra.Command{}
		cmd.Flags().String("target", c.target, "")
		got, err := genTarget(cmd)
		if (err == nil) != c.ok || (c.ok && got != c.target) {
			t.Errorf("target %q = %q, %v; want ok=%v", c.target, got, err, c.ok)
		}
	}
}
