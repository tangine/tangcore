//ff:func feature=cli type=command control=sequence
//ff:what TestReportCheck — reportCheck prints "ok" with no error (warnings on stderr) and returns the sorted, located lines as the error otherwise
package tangocli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestReportCheck covers every branch of reportCheck: no diagnostics prints
// "ok" and nothing on stderr; warnings only are printed to stderr and "ok"
// to stdout; an error diagnostic returns every line (sorted by path, columns
// located) as the error; a Funcs check diagnostic (TGV-033) fails like any
// error and sorts among the others.
func TestReportCheck(t *testing.T) {
	run := func(diags diag.List) (string, string, error) {
		cmd := NewCheckMdCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		err := reportCheck(cmd, diags)
		return out.String(), errOut.String(), err
	}
	dir := t.TempDir()
	md := filepath.Join(dir, "a.md")
	writeCheckFile(t, md, "# a\n\n- item\n")

	if out, errOut, err := run(nil); err != nil || out != "ok\n" || errOut != "" {
		t.Errorf("none: %q, %q, %v", out, errOut, err)
	}

	warn := diag.Warnf(diag.CodePackageDirName, md, 3, "w")
	if out, errOut, err := run(diag.List{warn}); err != nil || out != "ok\n" || errOut != md+":3:3: TGL-005 warning: w\n" {
		t.Errorf("warning: %q, %q, %v", out, errOut, err)
	}

	zero := filepath.Join(dir, "0.md")
	errDiag := diag.Errorf(diag.CodeCycle, zero, 2, "e")
	out, errOut, err := run(diag.List{warn, errDiag})
	want := zero + ":2:0: TGV-027 error: e\n" + md + ":3:3: TGL-005 warning: w"
	if err == nil || err.Error() != want || out != "" || errOut != "" {
		t.Errorf("error: %q, %q, %v, want error %q", out, errOut, err, want)
	}

	funcs := diag.Errorf(diag.CodeFuncsMissing, md, 3, "no Funcs")
	out, _, err = run(diag.List{warn, funcs})
	if err == nil || err.Error() != md+":3:3: TGL-005 warning: w\n"+md+":3:3: TGV-033 error: no Funcs" || out != "" {
		t.Errorf("funcs: %q, %v", out, err)
	}
}
