//ff:func feature=cli type=command control=sequence
//ff:what TestRunCheck — runCheck stats the path, checks a directory or one file, and reports "ok" or the diagnostics as an error
package tangocli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunCheck covers every branch of runCheck: a missing path and a file
// that is neither .md nor .geul are returned at once; a directory is checked
// package by package; a clean .geul prints "ok"; a .geul with a lint warning
// and a validation error returns both lines as the error, "ok" not printed.
func TestRunCheck(t *testing.T) {
	run := func(path string) (string, string, error) {
		cmd := NewCheckMdCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		err := runCheck(cmd, []string{path})
		return out.String(), errOut.String(), err
	}

	if _, _, err := run(filepath.Join(t.TempDir(), "does-not-exist.geul")); err == nil {
		t.Error("missing path: want an error")
	}

	txt := filepath.Join(t.TempDir(), "x.txt")
	writeCheckFile(t, txt, "hi\n")
	if _, _, err := run(txt); err == nil || !strings.Contains(err.Error(), "not a TANGO document file") {
		t.Errorf("x.txt: err = %v, want the not-a-document error", err)
	}

	root := writeCheckTree(t)
	if out, _, err := run(root); err == nil || !strings.Contains(err.Error(), "TGV-030 error") || out != "" {
		t.Errorf("directory: out %q, err %v, want TGV-030 and no ok", out, err)
	}

	clean := filepath.Join(stubbedDir(t), "transfer.geul")
	saveTangeul(t, clean, buildJudgeTransferDoc())
	if out, errOut, err := run(clean); err != nil || strings.TrimSpace(out) != "ok" || errOut != "" {
		t.Errorf("clean .geul: out %q, stderr %q, err %v", out, errOut, err)
	}

	bad := filepath.Join(t.TempDir(), "bad.geul")
	saveTangeul(t, bad, buildLintErrorDoc())
	out, _, err := run(bad)
	if err == nil || !strings.Contains(err.Error(), `undo when "n2" has no preceding do`) || !strings.Contains(err.Error(), " warning: ") {
		t.Errorf("bad .geul: err = %v, want the undo error and a warning line", err)
	}
	if strings.TrimSpace(out) == "ok" {
		t.Error("stdout must not print \"ok\" when validation fails")
	}
}
