//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestRenderCheckingWrapperPropagates — a failing checked case surfaces as the caller's Evaluate error; an explicit force compiles
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tango/go/internal/demomod"
	"github.com/toulminhq/tango/go/pkg/parser"
)

// TestRenderCheckingWrapperPropagates generates a document whose checked case
// `can inner` has a host rule that panics, builds it in a throwaway module and
// runs a test there: Evaluating `can review` (which checks `can inner`) must
// return an error carrying the inner failure — never a silent false (−1). The
// same document carries an explicit-force attack, so the build also proves
// `Attacks(x, 0.5)` compiles against the engine.
func TestRenderCheckingWrapperPropagates(t *testing.T) {
	src := "" +
		"## tango:Subject\n- this document is `demo` of `demo`\n\n" +
		"## tango:See\n- see `expression` from `github.com/toulminhq/tangostd/go/expression`\n\n" +
		"## tango:Rules\n- `explode` uses `explode`\n- `ok` uses `expression`.`IsAtLeast` with {value: ctx[\"score\"], target: 5}\n\n" +
		"## tango:Cases\n" +
		"- in case of `can inner`\n" +
		"  1. `explode` is a general rule\n" +
		"  2. `ok` is a counter rule\n" +
		"  3. `ok` attacks `explode` with force 0.5\n\n" +
		"- in case of `can review`\n" +
		"  1. `approved` is a general rule checking `can inner`\n"
	doc, err := parser.ParseSource(src, "propagate.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	dir := t.TempDir()
	files := map[string]string{
		"demo.go": out,
		"stub.go": "package demo\n\nimport \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n" +
			"func explode(ctx toulmin.Context, specs toulmin.Specs) (float64, any) { panic(\"boom\") }\n",
		"demo_test.go": "package demo\n\nimport (\n\t\"strings\"\n\t\"testing\"\n\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func TestPropagates(t *testing.T) {\n" +
			"\t_, err := canReviewGraph.Evaluate(toulmin.NewContext())\n" +
			"\tif err == nil || !strings.Contains(err.Error(), \"boom\") {\n" +
			"\t\tt.Fatalf(\"err = %v, want the inner failure\", err)\n\t}\n}\n",
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "demo", repoRoot); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if cmdOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated test failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
}
