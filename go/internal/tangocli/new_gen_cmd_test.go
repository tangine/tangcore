//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestNewGenCmd — NewGenCmd builds the gen subcommand
package tangocli

import "testing"

// TestNewGenCmd covers the single branch of NewGenCmd: it always returns a
// *cobra.Command populated with the "gen <dir|file> --target go -o <out>" use
// string, short description, an exact-one-arg validator, the runGen handler
// wired as RunE, and "target"/"t" and "out"/"o" flags defaulting to "" (no
// silent target).
func TestNewGenCmd(t *testing.T) {
	cmd := NewGenCmd()
	if cmd == nil {
		t.Fatal("NewGenCmd() returned nil")
	}
	if got, want := cmd.Use, "gen <dir|file> --target go -o <out>"; got != want {
		t.Errorf("Use = %q, want %q", got, want)
	}
	if got, want := cmd.Short, "Check TANGO documents and generate Go code from them"; got != want {
		t.Errorf("Short = %q, want %q", got, want)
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
	for name, short := range map[string]string{"target": "t", "out": "o"} {
		f := cmd.Flags().Lookup(name)
		if f == nil {
			t.Fatalf("expected a %q flag to be registered", name)
		}
		if f.Shorthand != short || f.DefValue != "" {
			t.Errorf("%s flag: shorthand %q default %q, want %q and \"\"", name, f.Shorthand, f.DefValue, short)
		}
	}
}
