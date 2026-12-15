//ff:func feature=tango type=util control=sequence
//ff:what TestToolchainRoundtrip — Doc→Save→Load AST drives validate/effects/gen identically to the direct AST
package tangeul

import (
	"go/format"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/effects"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// TestToolchainRoundtrip confirms the retargeting contract: an AST recovered via
// Save→Load feeds the unmodified toolchain (validate.Validate, validate.Lint,
// effects.Closure, gen.Generate) with results identical to the direct in-memory
// AST. validate passes and lint is empty, the effect closure is empty (the cases
// of the judgment-only document only judge), and gen output equals the direct-AST output and is
// gofmt-clean (Path/Line are unused by gen, so the .geul path stamp is inert).
func TestToolchainRoundtrip(t *testing.T) {
	direct := buildTransferDoc()

	dir := t.TempDir()
	writeFuncsStubs(t, dir, transferStubs)
	path := filepath.Join(dir, "transfer.geul")
	if err := Save(direct, path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if err := validate.Validate(loaded.AST); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if warns := validate.Lint(loaded.AST); len(warns) != 0 {
		t.Fatalf("Lint = %v, want none", warns)
	}

	cl, err := effects.Closure(loaded.AST, "transfer")
	if err != nil {
		t.Fatalf("Closure: %v", err)
	}
	if len(cl) != 0 {
		t.Fatalf("Closure = %+v, want none (cases only judge)", cl)
	}

	loadedCode, err := gen.Generate(loaded.AST)
	if err != nil {
		t.Fatalf("Generate(loaded): %v", err)
	}
	directCode, err := gen.Generate(direct.AST)
	if err != nil {
		t.Fatalf("Generate(direct): %v", err)
	}
	if loadedCode != directCode {
		t.Fatalf("gen output differs between loaded and direct AST")
	}
	formatted, err := format.Source([]byte(loadedCode))
	if err != nil {
		t.Fatalf("gofmt of gen output: %v", err)
	}
	if string(formatted) != loadedCode {
		t.Fatal("gen output is not gofmt-clean")
	}
}
