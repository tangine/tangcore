//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestCompileDoSpecs — a do with JSON-literal/2-step ctx/nested object-array arguments and two outputs runs against toulmin's in/out Backing
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestCompileDoSpecs generates a provides body whose do carries a number, a
// string, the other JSON literals (a float with exponent → float64, a negative
// integer → int64, true → bool, null → a present nil, an array mixing them and a
// string with JSON escapes), a two-step ctx argument (kebab-case names) and an object argument
// nesting ctx references (one missing: toulmin.Arg reports it as an
// unresolved ref, toulmin.OptArg reads it as nil), literals and an array of an
// object, plus two outputs (one two-step), and runs `go test` on it in a
// throwaway module: the host do reads its inputs with toulmin.Arg (numbers
// arrive as int64, the object as map[string]any read at call time) and writes
// its outputs with Backing.Set, which must land at ctx["out"]["token"] and
// ctx["n"]. toulmin.InSpec/OutSpec
// exist only in toulmin after v0.9.1, so the test is skipped when the toulmin
// the checkout resolves (go.mod, or its local replace) has no in_spec.go.
func TestCompileDoSpecs(t *testing.T) {
	src := "## tango:Subject\n- this document is `specs` of `specs`\n\n" +
		"## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n\n" +
		"## tango:Provides\n- provides `pay`\n" +
		"  1. do `charge` with {code: 403, message: \"m\", session-id: ctx[\"me\"][\"sid\"], " +
		"claims: {sid: ctx[\"me\"][\"sid\"], gone: ctx[\"nope\"], tags: [\"a\", 2, {x: ctx[\"me\"]}]}, " +
		"rate: -1.5e3, neg: -1, on: true, none: null, mix: [0.5, false, null, \"q\\\"}\"]} " +
		"into {token-hash: ctx[\"out\"][\"token\"], count: ctx[\"n\"]}\n"
	doc, err := parser.ParseSource(src, "specs.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	dir := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "specs", repoRoot); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	list := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/toulminhq/toulmin/go")
	list.Dir, list.Env = dir, env
	tdir, err := list.Output()
	if _, serr := os.Stat(filepath.Join(strings.TrimSpace(string(tdir)), "pkg", "toulmin", "in_spec.go")); err != nil || serr != nil {
		t.Skipf("toulmin at %q has no InSpec (released toulmin predates in/out Backing): %v %v", strings.TrimSpace(string(tdir)), err, serr)
	}
	files := map[string]string{
		"specs.go": out,
		"stub.go": "package specs\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func a(ctx toulmin.Context, backing toulmin.Backing) (float64, any) { return 1, nil }\n\n" +
			"func charge(ctx toulmin.Context, backing toulmin.Backing) error {\n" +
			"\tcode, err := toulmin.Arg[int64](ctx, backing, \"code\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tmsg, err := toulmin.Arg[string](ctx, backing, \"message\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tsid, err := toulmin.Arg[string](ctx, backing, \"session-id\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif _, err := toulmin.Arg[map[string]any](ctx, backing, \"claims\"); err == nil || !strings.Contains(err.Error(), \"unresolved ref nope\") {\n\t\treturn fmt.Errorf(\"required claims with a missing ref: %v\", err)\n\t}\n" +
			"\tclaims, err := toulmin.OptArg[map[string]any](ctx, backing, \"claims\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\ttags := claims[\"tags\"].([]any)\n\tme := tags[2].(map[string]any)[\"x\"].(map[string]any)\n" +
			"\tif claims[\"sid\"] != \"S1\" || claims[\"gone\"] != nil || tags[0] != \"a\" || tags[1] != int64(2) || me[\"sid\"] != \"S1\" {\n" +
			"\t\treturn fmt.Errorf(\"claims = %#v\", claims)\n\t}\n" +
			"\trate, err := toulmin.Arg[float64](ctx, backing, \"rate\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tneg, err := toulmin.Arg[int64](ctx, backing, \"neg\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\ton, err := toulmin.Arg[bool](ctx, backing, \"on\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tnone, present := backing.Get(ctx, \"none\")\n" +
			"\tmix, err := toulmin.Arg[[]any](ctx, backing, \"mix\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif rate != -1500 || neg != -1 || !on || none != nil || !present || mix[0] != float64(0.5) || mix[1] != false || mix[2] != nil || mix[3] != \"q\\\"}\" {\n" +
			"\t\treturn fmt.Errorf(\"literals = %v %v %v %#v %v %#v\", rate, neg, on, none, present, mix)\n\t}\n" +
			"\tif err := backing.Set(ctx, \"count\", len(tags)); err != nil {\n\t\treturn err\n\t}\n" +
			"\treturn backing.Set(ctx, \"token-hash\", fmt.Sprintf(\"%d/%s/%s\", code, msg, sid))\n}\n",
		"specs_test.go": "package specs\n\nimport (\n\t\"testing\"\n\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func TestPay(t *testing.T) {\n\tctx := toulmin.NewContext()\n\tctx.Set(\"me\", map[string]any{\"sid\": \"S1\"})\n" +
			"\tif err := Pay(ctx, nil); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tgot, _ := ctx.Get(\"out\")\n\tif m, ok := got.(map[string]any); !ok || m[\"token\"] != \"403/m/S1\" {\n\t\tt.Fatalf(\"ctx[out] = %#v\", got)\n\t}\n" +
			"\tif n, _ := ctx.Get(\"n\"); n != 3 {\n\t\tt.Fatalf(\"ctx[n] = %#v\", n)\n\t}\n}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir, cmd.Env = dir, env
	if cmdOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated test failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
}
