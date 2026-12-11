//ff:func feature=cli type=command control=sequence
//ff:what TestCheckOutputNotDir — checkOutputNotDir rejects only an existing directory
package tangocli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckOutputNotDir(t *testing.T) {
	dir := t.TempDir()
	if err := checkOutputNotDir(dir); err == nil {
		t.Error("directory: want error")
	}
	if err := checkOutputNotDir(filepath.Join(dir, "new.geul")); err != nil {
		t.Errorf("missing path: %v", err)
	}
	f := filepath.Join(dir, "f.geul")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputNotDir(f); err != nil {
		t.Errorf("existing file: %v", err)
	}
}
