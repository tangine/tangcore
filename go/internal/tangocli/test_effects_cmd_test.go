//ff:func feature=cli type=command control=sequence
//ff:what TestEffectsCmdTransfer — effects on both the "<file.geul> <endpoint>" and backticked-endpoint forms prints the transfer endpoint's (empty: no do in a .geul) effect summary
package tangocli

import (
	"bytes"
	"path/filepath"
	"testing"
)

// wantTransferEffects is the transfer fixture's effect summary. A provides
// do statement cannot be stored in a .geul, so an endpoint loaded from one has
// no do statements and its summary is empty (formatEffects' table is covered by
// its own test).
const wantTransferEffects = ""

// TestEffectsCmdTransfer saves the transfer fixture to a .geul file and runs
// "tango effects <file.geul> <endpoint>" with both a bare endpoint and a
// backticked endpoint argument, checking the output equals wantTransferEffects
// in both cases.
func TestEffectsCmdTransfer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transfer.geul")
	saveTangeul(t, path, buildTransferDoc())

	t.Run("file form with bare endpoint", func(t *testing.T) {
		cmd := NewRootCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"effects", path, "transfer"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if out.String() != wantTransferEffects {
			t.Errorf("effects output =\n%q\nwant\n%q", out.String(), wantTransferEffects)
		}
	})

	t.Run("file form with backticked endpoint", func(t *testing.T) {
		cmd := NewRootCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"effects", path, "`transfer`"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if out.String() != wantTransferEffects {
			t.Errorf("effects output =\n%q\nwant\n%q", out.String(), wantTransferEffects)
		}
	})
}
