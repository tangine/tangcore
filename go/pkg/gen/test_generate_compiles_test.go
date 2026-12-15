//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestCompileSyntheticDoc — Generate output builds and its endpoint do func runs required/when/unless/unconditional/once/gate/error-stop as specified
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestCompileSyntheticDoc generates a synthetic document whose only `see`
// package is toulmin's expression — a tango:Rules host rule, a "checking" node, a provides body mixing
// is-required declarations with when / unless / unconditional / once / gated
// do statements, and an on and an every-until Internal — and runs `go test`
// on the generated package in a throwaway module (no network) together with
// hand-written local do functions that record their calls. The generated test
// checks the do func semantics: a missing required field stops before any do,
// when fires on verdict > 0 and unless on verdict <= 0, once fires once per
// ctx, a failing do returns its error and stops the rest, and the exported
// Checking rule func returns the case verdict and its results.
func TestCompileSyntheticDoc(t *testing.T) {
	src := "" +
		"## tango:Subject\n- this document is `demo` of `demo`\n\n" +
		"## tango:See\n- see `expression` from `tangostd/expression`\n\n" +
		"## tango:Definitions\n- `threshold` means 5\n\n" +
		"## tango:Rules\n- `qualifies` uses `expression`.`IsAtLeast` with {value: ctx[\"score\"], target: 5}\n\n" +
		"## tango:Cases\n" +
		"- in case of `can approve`\n" +
		"  1. `amount` is required\n" +
		"  2. `qualifies` is a general rule\n\n" +
		"- in case of `can review`\n" +
		"  1. `approved` is a general rule checking `can approve`\n\n" +
		"## tango:Provides\n" +
		"- provides `approve`\n" +
		"  1. `amount` is required\n" +
		"  2. do `logIt` once when `can approve`\n" +
		"  3. do `deny` unless `can approve`\n" +
		"  4. do `audit`\n" +
		"  5. `score` is required\n" +
		"  6. do `celebrate` when `can review` if at least 75% certain\n\n" +
		"## tango:Internal\n" +
		"- on `start`\n" +
		"  1. do `audit`\n" +
		"- every 1s until `can review`\n" +
		"  1. do `logIt` once when `can approve`\n"
	doc, err := parser.ParseSource(src, "synthetic.md")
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
		"stub.go": "package demo\n\nimport (\n\t\"errors\"\n\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"var calls []string\n\nvar failAudit bool\n\n" +
			"func logIt(ctx toulmin.Context, backing toulmin.Backing) error { calls = append(calls, \"logIt\"); return nil }\n" +
			"func deny(ctx toulmin.Context, backing toulmin.Backing) error { calls = append(calls, \"deny\"); return nil }\n" +
			"func celebrate(ctx toulmin.Context, backing toulmin.Backing) error { calls = append(calls, \"celebrate\"); return nil }\n" +
			"func audit(ctx toulmin.Context, backing toulmin.Backing) error {\n\tcalls = append(calls, \"audit\")\n" +
			"\tif failAudit {\n\t\treturn errors.New(\"audit failed\")\n\t}\n\treturn nil\n}\n",
		"demo_test.go": "package demo\n\nimport (\n\t\"errors\"\n\t\"reflect\"\n\t\"testing\"\n\n" +
			"\t\"github.com/toulminhq/tangocore/go/pkg/tango\"\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func run(t *testing.T, ctx toulmin.Context, want []string) error {\n\tt.Helper()\n\tcalls = nil\n" +
			"\terr := Approve(ctx, nil)\n\tif !reflect.DeepEqual(calls, want) {\n\t\tt.Fatalf(\"calls = %v, want %v\", calls, want)\n\t}\n\treturn err\n}\n\n" +
			"func TestApprove(t *testing.T) {\n" +
			"\tif err := run(t, toulmin.NewContext(), nil); !errors.Is(err, tango.ErrRequired) {\n\t\tt.Fatalf(\"missing amount: %v\", err)\n\t}\n" +
			"\tctx := toulmin.NewContext()\n\tctx.Set(\"amount\", 10)\n\tctx.Set(\"score\", 9)\n" +
			"\tif err := run(t, ctx, []string{\"logIt\", \"audit\", \"celebrate\"}); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tif err := run(t, ctx, []string{\"audit\", \"celebrate\"}); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tlow := toulmin.NewContext()\n\tlow.Set(\"amount\", 10)\n\tlow.Set(\"score\", 1)\n" +
			"\tif err := run(t, low, []string{\"deny\", \"audit\"}); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tnoScore := toulmin.NewContext()\n\tnoScore.Set(\"amount\", 10)\n" +
			"\tif err := run(t, noScore, []string{\"deny\", \"audit\"}); !errors.Is(err, tango.ErrRequired) {\n\t\tt.Fatalf(\"missing score: %v\", err)\n\t}\n" +
			"\tfailAudit = true\n" +
			"\tif err := run(t, low, []string{\"deny\", \"audit\"}); err == nil || err.Error() != \"audit failed\" {\n\t\tt.Fatalf(\"failing do: %v\", err)\n\t}\n\tfailAudit = false\n" +
			"\tif v, ev := CheckingCanApprove(ctx, nil); v != 1 || len(ev.([]toulmin.EvalResult)) != 1 {\n\t\tt.Fatalf(\"CheckingCanApprove = %v, %v\", v, ev)\n\t}\n" +
			"\tif v, ev := CheckingCanApprove(low, nil); v != -1 || ev == nil {\n\t\tt.Fatalf(\"CheckingCanApprove(low) = %v, %v\", v, ev)\n\t}\n" +
			"\tcalls = nil\n\tif err := onDemoStart0(ctx, nil); err != nil || !reflect.DeepEqual(calls, []string{\"audit\"}) {\n\t\tt.Fatalf(\"onDemoStart0 = %v, %v\", err, calls)\n\t}\n" +
			"\t_ = tickDemoCanApprove1\n}\n",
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
