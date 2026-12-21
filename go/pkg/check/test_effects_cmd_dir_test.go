//ff:func feature=check type=test control=sequence
//ff:what TestEffectsCmdDirForm — effects on "<subject>.<endpoint> --dir <d>" scans a directory by Subject
package check

import (
	"bytes"
	"path/filepath"
	"testing"
)

// TestEffectsCmdDirForm saves the transfer fixture into a directory, then runs
// "tangdown effects transfer.`transfer` --dir <d>" and checks it locates the
// .geul by its Subject and reproduces the same effect summary as the direct
// file form.
func TestEffectsCmdDirForm(t *testing.T) {
	dir := t.TempDir()
	saveTangeul(t, filepath.Join(dir, "transfer.geul"), buildTransferDoc())

	var out bytes.Buffer
	var cliErr bytes.Buffer
	if code := runCLI(t, []string{"effects", "transfer.`transfer`", "--dir", dir}, &out, &cliErr); code != 0 {
		t.Fatalf("exit %d: %s", code, cliErr.String())
	}
	if out.String() != wantTransferEffects {
		t.Errorf("effects --dir output =\n%q\nwant\n%q", out.String(), wantTransferEffects)
	}
}
