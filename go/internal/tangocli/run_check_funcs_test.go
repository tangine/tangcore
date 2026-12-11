//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestRunCheckFuncs — a valid document calling a package without Funcs fails check with the Funcs error
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunCheckFuncs encodes a document inside a throwaway module whose
// package nofuncs declares no Funcs. The document validates, so the error
// comes from gen.CheckFuncs and "ok" is not printed.
func TestRunCheckFuncs(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":             "module example.com/clifx\n\ngo 1.22\n",
		"nofuncs/nofuncs.go": "package nofuncs\n",
	}
	for name, src := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	md := "# clifx\n\n## tango:Subject\n- this document is `clifx` of `p`\n\n## tango:See\n- see `ext` from `example.com/clifx/nofuncs`\n\n" +
		"## tango:Cases\n- in case of `can pass`\n  1. `passes` is a general rule using `ext`.`Check`\n"
	geul := encodeMD(t, dir, "policy", md)

	cmd := NewCheckMdCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	err := runCheck(cmd, []string{geul})
	if err == nil || !strings.Contains(err.Error(), "rule `ext`.`Check`: package \"example.com/clifx/nofuncs\" has no Funcs") {
		t.Fatalf("err = %v, want the no-Funcs error (stderr: %s)", err, errOut.String())
	}
	if strings.TrimSpace(out.String()) == "ok" {
		t.Error("stdout must not print \"ok\" when the Funcs check fails")
	}
}
