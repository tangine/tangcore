//ff:func feature=check type=test control=sequence
//ff:what judgmentOnlyFixture — read a corpus document, require `tangdown encode` to refuse its provides do statements, return its judgment-only part
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// judgmentOnlyFixture reads the document at path, whose provides body holds do
// statements, and runs `tangdown encode` on a copy of it: the .geul stream has no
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
	var stderr bytes.Buffer
	code := runCLI(t, []string{"encode", full, "-o", filepath.Join(t.TempDir(), "full.geul")}, &bytes.Buffer{}, &stderr)
	want := "provides \"" + endpoint + "\": a do statement cannot be encoded"
	if code != 1 || !strings.Contains(stderr.String(), want) {
		t.Fatalf("%s: encode err = %v, want %q", path, stderr.String(), want)
	}
	return judgmentOnlySource(src)
}
