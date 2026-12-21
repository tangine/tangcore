//ff:func feature=tangdown type=util control=sequence
//ff:what TestSaveMode — a saved .geul file is world-readable 0644, not the temp file's 0600
package tangeul

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSaveMode saves a document and checks the permission bits of the result.
func TestSaveMode(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x.geul")
	if err := Save(buildTransferDoc(), out); err != nil {
		t.Fatalf("Save: %v", err)
	}
	fi, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o644 {
		t.Fatalf("mode = %o, want 644", got)
	}
}
