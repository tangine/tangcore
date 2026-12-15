//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestGenGeul — genGeul prints or writes one generated document and fails on an -o ending in .go, unresolved imports, a refused document and an -o that is a file
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// TestGenGeul calls genGeul on the transfer fixture (stdout and -o folder)
// and on its error cases, mirroring TestRunGenBranches's fixtures.
func TestGenGeul(t *testing.T) {
	read := func(path string) *ast.Document {
		d, diags := registry.ReadDocument(path)
		if d == nil {
			t.Fatalf("ReadDocument %s: %v", path, diags)
		}
		return d
	}
	judge := filepath.Join(stubbedDir(t), "transfer.geul")
	saveTangeul(t, judge, buildJudgeTransferDoc())
	nomod := stubbedDir(t)
	saveTangeul(t, filepath.Join(nomod, "transfer.geul"), buildJudgeTransferDoc())
	if err := os.MkdirAll(filepath.Join(nomod, "bank", "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	saveTangeul(t, filepath.Join(nomod, "bank", "core", "core.geul"), buildJudgeTransferDoc())
	zero := filepath.Join(t.TempDir(), "tick.geul")
	saveTangeul(t, zero, buildZeroTickDoc())
	file := filepath.Join(t.TempDir(), "file")
	writeCheckFile(t, file, "x\n")

	cmd := &cobra.Command{}
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	if err := genGeul(cmd, read(judge), judge, ""); err != nil || !strings.Contains(stdout.String(), "package transfer") {
		t.Errorf("stdout: err = %v, out %q", err, stdout.String())
	}
	out := filepath.Join(t.TempDir(), "out")
	if err := genGeul(cmd, read(judge), judge, out); err != nil {
		t.Errorf("-o folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "transfer.go")); err != nil {
		t.Errorf("transfer.go: %v", err)
	}
	for _, c := range []struct {
		name, path, out, want string
	}{
		{"-o .go", judge, "x.go", "-o is an output folder"},
		{"imports", filepath.Join(nomod, "transfer.geul"), "", "no go.mod"},
		{"generate", zero, "", "7:00"},
		{"-o is a file", judge, file, "not a directory"},
	} {
		if err := genGeul(cmd, read(c.path), c.path, c.out); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}
