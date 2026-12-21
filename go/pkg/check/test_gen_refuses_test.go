//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestGenRefuses — gen fails without generating on a missing or unknown --target and on any check error, printing check's lines
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenRefuses covers what tangdown gen refuses: no --target and an unknown
// one are usage errors (exit 2), and a tree with a check error (writeCheckTree,
// whose refunds package repeats a rule) fails with exit 1 and the very
// lines `tangdown check md` prints, with the output folder never created.
func TestGenRefuses(t *testing.T) {
	root := writeCheckTree(t)
	out := filepath.Join(t.TempDir(), "out")
	for _, tt := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"missing target", []string{"gen", root, "-o", out}, 2, "target is required"},
		{"unknown target", []string{"gen", root, "--target", "rust", "-o", out}, 2, `target: expected one of [go]`},
		{"check error", []string{"gen", root, "--target", "go", "-o", out}, 1, "TGV-"},
	} {
		var stdout, stderr bytes.Buffer
		if code := runCLI(t, tt.args, &stdout, &stderr); code != tt.code || !strings.Contains(stderr.String(), tt.want) {
			t.Errorf("%s: exit %d, stderr %q; want exit %d with %q", tt.name, code, stderr.String(), tt.code, tt.want)
		}
	}
	var stdout, checkErr, genErr bytes.Buffer
	runCLI(t, []string{"check", "md", root}, &stdout, &checkErr)
	runCLI(t, []string{"gen", root, "--target", "go", "-o", out}, &stdout, &genErr)
	if checkErr.String() != genErr.String() {
		t.Errorf("gen stderr %q, want check's %q", genErr.String(), checkErr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("output folder exists (%v), want nothing generated", err)
	}
}
