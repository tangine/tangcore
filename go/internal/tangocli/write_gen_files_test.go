//ff:func feature=cli type=command control=sequence
//ff:what TestWriteGenFiles — writeGenFiles fails on a file path that cannot be made relative to the input root
package tangocli

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/translatego"
)

// TestWriteGenFiles covers writeGenFiles's filepath.Rel error: a relative
// file path against an absolute root (translatego's paths always lie under the root
// runGen passes, so only a direct call reaches it).
func TestWriteGenFiles(t *testing.T) {
	if err := writeGenFiles("/abs", t.TempDir(), []translatego.File{{Path: "rel.go"}}); err == nil {
		t.Error("writeGenFiles: err = nil, want the filepath.Rel error")
	}
}
