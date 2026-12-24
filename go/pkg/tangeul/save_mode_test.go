//ff:func feature=tangdown type=util control=sequence
//ff:what TestSaveMode — a new .geul file is world-readable 0644, not the temp file's 0600; an existing one keeps its mode
package tangeul

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSaveMode saves a document and checks the permission bits of the result,
// then narrows them and saves over the file.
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
	if err := os.Chmod(out, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(buildTransferDoc(), out); err != nil {
		t.Fatalf("Save over the file: %v", err)
	}
	if fi, err = os.Stat(out); err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode after saving again = %o, want 600 kept", got)
	}
}
