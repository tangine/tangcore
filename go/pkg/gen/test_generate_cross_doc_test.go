//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestGenerateCrossDoc — two packages where one alias-checks the other's case (keyword alias renamed, import path from GenerateOptions.Imports) actually go build together
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/internal/demomod"
	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestGenerateCrossDoc is the strongest verification of cross-package
// checking: gate.md defines a case that gate itself never checks, and turn.md
// alias-checks it via `checking `gate`.`can pass“. Each document is generated
// into its own Go package directory inside a throwaway module, and the two
// packages must compile together — proving gen emits an exported
// `gate.CheckingCanPass` wrapper in the gate package and a matching
// cross-package call plus the import the caller resolved (registry.TangdownImports
// in the CLI; given directly here, since gen's tests cannot import registry)
// in the turn package.
func TestGenerateCrossDoc(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	mod := t.TempDir()
	if err := demomod.Write(mod, "reinsdemo", repoRoot); err != nil {
		t.Fatal(err)
	}

	gateDir := filepath.Join(mod, "gate")
	turnDir := filepath.Join(mod, "turn")
	if err := os.MkdirAll(gateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(turnDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// gate defines `can pass` but never checks it itself — it is referenced
	// only from turn, exercising the "every case is externally addressable"
	// wrapper expansion.
	gateSrc := "" +
		"## tangdown:Subject\n- this document is `gate` of `gate`\n\n" +
		"## tangdown:See\n- see `expression` from `tangstd/expression`\n\n" +
		"## tangdown:Rules\n- `qualifies` uses `expression`.`IsAtLeast` with {value: ctx[\"score\"], target: 5}\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `can pass`\n" +
		"  1. `qualifies` is a general rule\n\n" +
		"## tangdown:Provides\n" +
		"- provides `release`\n" +
		"  1. `score` is required\n"

	// turn alias-checks gate's case through a See whose path is the gate
	// package directory. The alias is `error`, a Go predeclared identifier, so
	// gen imports it as errorpkg and every selector through it uses that.
	turnSrc := "" +
		"## tangdown:Subject\n- this document is `turn` of `turn`\n\n" +
		"## tangdown:See\n- see `error` from `../gate`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `submit`\n" +
		"  1. `gate ok` is a general rule checking `error`.`can pass`\n"

	gatePath := filepath.Join(gateDir, "gate.md")
	turnPath := filepath.Join(turnDir, "turn.md")

	gateDoc, err := parser.ParseSource(gateSrc, gatePath)
	if err != nil {
		t.Fatalf("parse gate: %v", err)
	}
	turnDoc, err := parser.ParseSource(turnSrc, turnPath)
	if err != nil {
		t.Fatalf("parse turn: %v", err)
	}

	gateOut, err := Generate(gateDoc)
	if err != nil {
		t.Fatalf("generate gate: %v", err)
	}
	turnOut, err := GenerateWithOptions(turnDoc, GenerateOptions{Imports: map[string]string{"error": "reinsdemo/gate"}})
	if err != nil {
		t.Fatalf("generate turn: %v", err)
	}

	// gate exports the wrapper the cross-package call needs.
	if !strings.Contains(gateOut, "func CheckingCanPass(ctx tangine.Context, backing tangine.Backing) (float64, any)") {
		t.Errorf("gate output missing exported CheckingCanPass wrapper:\n%s", gateOut)
	}
	// turn calls it cross-package and imports the resolved gate package path.
	if !strings.Contains(turnOut, "errorpkg.CheckingCanPass") {
		t.Errorf("turn output missing cross-package call errorpkg.CheckingCanPass:\n%s", turnOut)
	}
	if !strings.Contains(turnOut, `errorpkg "reinsdemo/gate"`) {
		t.Errorf("turn output missing the resolved import of the gate package:\n%s", turnOut)
	}

	if err := os.WriteFile(filepath.Join(gateDir, "gate.go"), []byte(gateOut), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(turnDir, "turn.go"), []byte(turnOut), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = mod
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cross-package go build failed: %v\n%s\n--- gate ---\n%s\n--- turn ---\n%s", err, out, gateOut, turnOut)
	}
}
