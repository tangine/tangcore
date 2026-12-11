//ff:func feature=cli type=command control=sequence
//ff:what TestDiagSource — diagSource gives a .geul's Source Text, a .md's bytes, and nil for what cannot be read
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestDiagSource covers every branch of diagSource: a readable .geul gives
// its Source Text, a broken .geul nil, a readable .md its bytes, a missing
// path nil.
func TestDiagSource(t *testing.T) {
	dir := t.TempDir()
	geul := filepath.Join(dir, "transfer.geul")
	saveTangeul(t, geul, buildJudgeTransferDoc())
	if got := diagSource(geul); len(got) == 0 {
		t.Error(".geul: want its Source Text")
	}
	broken := filepath.Join(dir, "broken.geul")
	writeCheckFile(t, broken, "not a stream")
	if got := diagSource(broken); got != nil {
		t.Errorf("broken .geul = %q, want nil", got)
	}
	md := filepath.Join(dir, "a.md")
	writeCheckFile(t, md, "# a\n")
	if got := string(diagSource(md)); got != "# a\n" {
		t.Errorf(".md = %q", got)
	}
	if got := diagSource(filepath.Join(dir, "missing.md")); got != nil {
		t.Errorf("missing = %q, want nil", got)
	}
}
