//ff:func feature=cli type=command control=sequence
//ff:what judgmentOnlyFixture — read a corpus document, require `tango encode` to refuse its provides do statements, return its judgment-only part
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// judgmentOnlyFixture reads the document at path, whose provides body holds do
// statements, and runs `tango encode` on a copy of it: the .geul stream has no
// slot for a provides do statement yet, so the command must fail with the
// stream's explicit error naming endpoint. It returns the document's
// judgment-only part (judgmentOnlySource), which does round-trip.
func judgmentOnlyFixture(t *testing.T, path, endpoint string) []byte {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	full := filepath.Join(t.TempDir(), filepath.Base(path))
	if err := os.WriteFile(full, src, 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
	cmd := NewRootCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"encode", full, "-o", filepath.Join(t.TempDir(), "full.geul")})
	want := "provides \"" + endpoint + "\": a do statement cannot be encoded"
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: encode err = %v, want %q", path, err, want)
	}
	return judgmentOnlySource(src)
}
