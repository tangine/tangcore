//ff:func feature=tangdown type=util control=sequence
//ff:what TestGoMod — GoMod pins tangine's and tangstd's versions, replaces tangdown with the checkout and carries local tangine and tangstd replaces
package demomod

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	// Keeps the tangstd require in go.mod (go mod tidy drops it otherwise):
	// GoMod pins generated demo modules to the tangstd version required here.
	_ "github.com/tangine/tangstd/go/pkg/expression"
)

// TestGoMod checks the rendered go.mod with and without local tangine and
// tangstd replaces in the checkout, and the errors for a missing go.mod and a
// go.mod that does not require tangine or tangstd.
func TestGoMod(t *testing.T) {
	root := t.TempDir()
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("missing go.mod: expected error")
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("module x\n")
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("no tangine require: expected error")
	}
	write("module x\n\nrequire " + tangineModule + " v0.9.1\n")
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("no tangstd require: expected error")
	}
	reqs := "module x\n\nrequire " + tangineModule + " v0.9.1\nrequire " + tangstdModule + " v0.1.0\n"
	write(reqs)
	got, err := GoMod("m", root)
	if err != nil || !strings.Contains(got, tangineModule+" v0.9.1") || !strings.Contains(got, tangstdModule+" v0.1.0") || !strings.Contains(got, "replace "+tangdownModule+" => "+root) || strings.Contains(got, "replace "+tangineModule) || strings.Contains(got, "replace "+tangstdModule) {
		t.Fatalf("plain = %q, %v", got, err)
	}
	write(reqs + "\nreplace " + tangineModule + " => /abs/t\nreplace " + tangstdModule + " => /abs/s\n")
	if got, err := GoMod("m", root); err != nil || !strings.HasSuffix(got, "replace "+tangineModule+" => /abs/t\nreplace "+tangstdModule+" => /abs/s\n") {
		t.Fatalf("with replace = %q, %v", got, err)
	}
}
