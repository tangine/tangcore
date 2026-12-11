//ff:func feature=cli type=command control=sequence
//ff:what TestPreEncode — preEncode skips non-.md input, surfaces read/locale errors, and checks the output path
package tangocli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func TestPreEncode(t *testing.T) {
	dir := t.TempDir()
	cmd := NewEncodeCmd()
	if err := preEncode(cmd, []string{"x.txt"}); err != nil {
		t.Errorf("non-.md input: %v, want nil (runEncode reports it)", err)
	}
	if err := preEncode(cmd, []string{filepath.Join(dir, "none.md")}); err == nil {
		t.Error("missing input: want read error")
	}
	md := filepath.Join(dir, "a.md")
	if err := os.WriteFile(md, []byte("## tango:Subject\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := preEncode(cmd, []string{md}); err != nil {
		t.Errorf("fresh default output: %v", err)
	}
	if err := cmd.Flags().Set("out", dir); err != nil {
		t.Fatal(err)
	}
	if err := preEncode(cmd, []string{md}); err == nil {
		t.Error("-o directory: want error")
	}
	bad := filepath.Join(dir, "b.md")
	if err := os.WriteFile(bad, []byte("none\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := preEncode(cmd, []string{bad}); err == nil {
		t.Error("no header: want locale error")
	}
	if err := preEncode(&cobra.Command{Use: "bare"}, []string{md}); err == nil {
		t.Error("missing out flag: want flag lookup error")
	}
}
