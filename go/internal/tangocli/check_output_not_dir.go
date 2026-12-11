//ff:func feature=cli type=command control=sequence
//ff:what checkOutputNotDir — error when an output path names an existing directory
package tangocli

import (
	"fmt"
	"os"
)

// checkOutputNotDir returns an error when out names an existing directory, so a
// command can refuse it up front ("output path D is a directory; -o/--out needs
// a file path"). A path that does not exist yet, or any other stat failure, is left for
// the write itself to report.
func checkOutputNotDir(out string) error {
	fi, err := os.Stat(out)
	if err != nil || !fi.IsDir() {
		return nil
	}
	return fmt.Errorf("output path %s is a directory; -o/--out needs a file path", out)
}
