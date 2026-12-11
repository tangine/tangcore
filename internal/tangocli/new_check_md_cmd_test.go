//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestNewCheckMdCmd — NewCheckMdCmd builds the check md subcommand
package tangocli

import (
	"strings"
	"testing"
)

// TestNewCheckMdCmd covers the single branch of NewCheckMdCmd: it always returns
// a *cobra.Command with the "md <file.md|file.geul|dir>" use string, the
// short and long help, an exact-one-arg validator, and the runCheck handler
// wired as RunE.
func TestNewCheckMdCmd(t *testing.T) {
	cmd := NewCheckMdCmd()
	if cmd == nil {
		t.Fatal("NewCheckMdCmd() returned nil")
	}
	if got, want := cmd.Use, "md <file.md|file.geul|dir>"; got != want {
		t.Errorf("Use = %q, want %q", got, want)
	}
	if got, want := cmd.Short, "Check a TANGO document, or every TANGO package under a directory"; got != want {
		t.Errorf("Short = %q, want %q", got, want)
	}
	for _, want := range []string{"path:line:col: CODE severity: message", "recursively", "exit status is 1"} {
		if !strings.Contains(cmd.Long, want) {
			t.Errorf("Long lacks %q", want)
		}
	}
	if cmd.Args == nil {
		t.Fatal("Args must be set")
	}
	if err := cmd.Args(cmd, []string{"one"}); err != nil {
		t.Errorf("Args(1 arg) = %v, want nil", err)
	}
	if err := cmd.Args(cmd, []string{}); err == nil {
		t.Error("Args(0 args) = nil, want error")
	}
	if cmd.RunE == nil {
		t.Fatal("RunE must be set")
	}
}
