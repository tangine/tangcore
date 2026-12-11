//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestRunGenBranches — gen fails on flag, input, check, import resolution, generation and output errors
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRunGenBranches covers runGen's error branches: a command without the
// target or out flag; a missing input, one that is no TANGO document, a .geul
// with a validation error; for a directory, no -o, a tree outside any Go
// module (registry.TangoImports during generation), an -o that is a file and
// a generated file's place taken by a folder; for a .geul, an -o ending in
// .go, no go.mod, a document gen refuses (a time-of-day `every` schedule,
// which validate only warns about) and an -o that is a file; a document
// calling through a See whose Go package cannot be located (TGV-040).
func TestRunGenBranches(t *testing.T) {
	tree, nomodTree := writeGenTree(t, true), writeGenTree(t, false)
	writeFuncsStubs(t, nomodTree, docStubs)
	zero := filepath.Join(t.TempDir(), "tick.geul")
	saveTangeul(t, zero, buildZeroTickDoc())
	bad := filepath.Join(t.TempDir(), "bad.geul")
	saveTangeul(t, bad, buildLintErrorDoc())
	judge := filepath.Join(stubbedDir(t), "transfer.geul")
	saveTangeul(t, judge, buildJudgeTransferDoc())
	nomod := stubbedDir(t)
	saveTangeul(t, filepath.Join(nomod, "transfer.geul"), buildJudgeTransferDoc())
	if err := os.MkdirAll(filepath.Join(nomod, "bank", "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	saveTangeul(t, filepath.Join(nomod, "bank", "core", "core.geul"), buildJudgeTransferDoc())
	load := filepath.Join(t.TempDir(), "load.md")
	writeCheckFile(t, load, "## tango:Subject\n- this document is `l` of `load`\n\n## tango:See\n- see `m` from `example.com/missing`\n\n"+
		"## tango:Rules\n- `ok` uses `m`.`X`\n\n## tango:Cases\n- in case of `n`\n  1. `ok` is a general rule\n")
	txt := filepath.Join(t.TempDir(), "notes.txt")
	writeCheckFile(t, txt, "hi\n")
	file := filepath.Join(t.TempDir(), "file")
	writeCheckFile(t, file, "x\n")
	taken := t.TempDir()
	if err := os.MkdirAll(filepath.Join(taken, "bank", "account.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	targetOnly := &cobra.Command{}
	targetOnly.Flags().String("target", "go", "")
	for _, tt := range []struct {
		name string
		cmd  *cobra.Command
		path string
		want string
	}{
		{"target flag", &cobra.Command{}, judge, "target"},
		{"out flag", targetOnly, judge, "out"},
		{"stat", genCmdWith(t), filepath.Join(t.TempDir(), "none.geul"), "no such file"},
		{"not a document", genCmdWith(t), txt, "not a TANGO document file"},
		{"validate", genCmdWith(t), bad, `undo when "n2" has no preceding do`},
		{"dir without -o", genCmdWith(t), tree, "-o/--out is required"},
		{"dir imports", genCmdWith(t, "-o", t.TempDir()), nomodTree, "go.mod"},
		{"dir -o is a file", genCmdWith(t, "-o", file), tree, "not a directory"},
		{"dir file taken", genCmdWith(t, "-o", taken), tree, "is a directory"},
		{"geul -o .go", genCmdWith(t, "-o", "x.go"), judge, "-o is an output folder"},
		{"geul imports", genCmdWith(t), filepath.Join(nomod, "transfer.geul"), "no go.mod"},
		{"geul generate", genCmdWith(t), zero, `7:00`},
		{"geul -o is a file", genCmdWith(t, "-o", file), judge, "not a directory"},
		{"funcs load", genCmdWith(t), load, "load.md:5:16: TGV-040 error: see `m`: cannot locate Go package \"example.com/missing\""},
	} {
		tt.cmd.SetOut(&bytes.Buffer{})
		tt.cmd.SetErr(&bytes.Buffer{})
		if err := runGen(tt.cmd, []string{tt.path}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}
