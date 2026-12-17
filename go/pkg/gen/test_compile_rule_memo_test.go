//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestCompileRuleMemo — the engine memo shares a rule result between cases until a ctx write; a case is judged once per execution; nested CtxRefs resolve at read time
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/internal/demomod"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestCompileRuleMemo generates, from a hand-built document, three cases whose
// nodes use the same-package rule `expensive` — cases a and b with the same
// `{…}` arguments (a ctx reference and a literal object), case c with a
// different literal — plus a second rule `flagRule` in b, and an endpoint whose do
// statements are, in order: unless a (does not fire), when b (fires), unless c
// (fires), when a (fires). The do `mark` counts its calls and writes ctx (so
// it clears the toulmin engine memo) and spoils req.pw. It runs `go test` on
// the result in a throwaway module and checks, per execution: expensive runs
// twice — a and b share one result because nothing wrote ctx between their
// judgments (the engine memo; the rule is registered directly, not through a
// wrapper), c has other backing — and the last step reuses a's first verdict
// although req.pw changed in between (the generated case verdict cache), so
// mark fires three times. A second execution evaluates again; graphs
// evaluated outside an execution share results until the next ctx write.
// ctx references nested in rule `{…}` arguments (an array of objects) and in a
// do argument object are toulmin.CtxRef values the host functions read
// resolved to the current ctx (toulmin.Arg).
func TestCompileRuleMemo(t *testing.T) {
	args := func(pw ast.DoArg) []ast.DoArg {
		pw.Name = "pw"
		return []ast.DoArg{pw, {Name: "opts", Kind: ast.ObjectArg, Items: []ast.DoArg{
			{Name: "min", Kind: ast.NumberArg, Value: "2"},
			{Name: "deep", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "pw", Kind: ast.CtxArg, Value: "req", Sub: "pw"}}}}},
		}}}
	}
	shared := ast.DoArg{Kind: ast.CtxArg, Value: "req", Sub: "pw"}
	using := &ast.Ref{Name: "expensive"}
	markArgs := []ast.DoArg{{Name: "info", Kind: ast.ObjectArg, Items: []ast.DoArg{
		{Name: "who", Kind: ast.CtxArg, Value: "req", Sub: "pw"},
		{Name: "seen", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "marks"}}},
	}}}
	doc := &ast.Document{
		Package: "memo", Subject: "memo",
		Cases: []ast.Case{
			{Name: "a", Nodes: []ast.Node{{Name: "verified", Role: ast.GeneralRule, Using: using, Args: args(shared)}}},
			{Name: "b", Attacks: []ast.Attack{{Target: "checked", Attacker: "flag"}}, Nodes: []ast.Node{
				{Name: "checked", Role: ast.GeneralRule, Using: using, Args: args(shared)},
				{Name: "flag", Role: ast.ExceptRule, Using: &ast.Ref{Name: "flagRule"}},
			}},
			{Name: "c", Nodes: []ast.Node{{Name: "other", Role: ast.GeneralRule, Using: using, Args: args(ast.DoArg{Kind: ast.StringArg, Value: "x"})}}},
		},
		Provides: []ast.Endpoint{{Name: "login", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "mark"}, Args: markArgs, Node: "a", Unless: true, Line: 1},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "mark"}, Args: markArgs, Node: "b", Line: 2},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "mark"}, Args: markArgs, Node: "c", Unless: true, Line: 3},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "mark"}, Args: markArgs, Node: "a", Line: 4},
		}}},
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
	if err := demomod.Write(dir, "memo", repoRoot); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"memo.go": out,
		"stub.go": "package memo\n\nimport \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n" +
			"var calls, flagCalls int\n\n" +
			"func expensive(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {\n\tcalls++\n" +
			"\tpw, err := toulmin.Arg[string](ctx, backing, \"pw\")\n\tif err != nil {\n\t\tpanic(err)\n\t}\n" +
			"\topts, err := toulmin.Arg[map[string]any](ctx, backing, \"opts\")\n\tif err != nil || opts[\"min\"] != int64(2) {\n\t\tpanic(opts)\n\t}\n" +
			"\treq, _ := ctx.Get(\"req\")\n\tif deep := opts[\"deep\"].([]any)[0].(map[string]any); deep[\"pw\"] != req.(map[string]any)[\"pw\"] {\n\t\tpanic(deep)\n\t}\n" +
			"\tif pw == \"ok\" {\n\t\treturn 1, nil\n\t}\n\treturn -1, nil\n}\n\n" +
			"func flagRule(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {\n\tflagCalls++\n\treturn -1, nil\n}\n\n" +
			"func mark(ctx toulmin.Context, backing toulmin.Backing) error {\n\tn, _ := ctx.Get(\"marks\")\n" +
			"\tinfo, err := toulmin.Arg[map[string]any](ctx, backing, \"info\")\n\treq, _ := ctx.Get(\"req\")\n" +
			"\tif err != nil || info[\"who\"] != req.(map[string]any)[\"pw\"] || info[\"seen\"].([]any)[0] != n {\n\t\tpanic(info)\n\t}\n" +
			"\tctx.Set(\"marks\", n.(int)+1)\n" +
			"\tctx.Set(\"req\", map[string]any{\"pw\": \"bad\"})\n\treturn nil\n}\n",
		"memo_test.go": "package memo\n\nimport (\n\t\"testing\"\n\n\t\"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func TestMemo(t *testing.T) {\n\tctx := toulmin.NewContext()\n\tctx.Set(\"marks\", 0)\n" +
			"\tfor run := 1; run <= 2; run++ {\n\t\tctx.Set(\"req\", map[string]any{\"pw\": \"ok\"})\n" +
			"\t\tif err := Login(ctx, nil); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n" +
			"\t\tif calls != 2*run || flagCalls != run {\n\t\t\tt.Fatalf(\"run %d: expensive ran %d times, flagRule %d times\", run, calls, flagCalls)\n\t\t}\n" +
			"\t\tif m, _ := ctx.Get(\"marks\"); m != 3*run {\n\t\t\tt.Fatalf(\"run %d: marks = %v\", run, m)\n\t\t}\n\t}\n" +
			"\tctx.Set(\"req\", map[string]any{\"pw\": \"ok\"})\n" +
			"\tif _, _, err := aGraph.Evaluate(ctx); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tif _, _, err := bGraph.Evaluate(ctx); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tif calls != 5 || flagCalls != 3 {\n\t\tt.Fatalf(\"outside an execution: expensive ran %d times (want 5), flagRule %d (want 3)\", calls, flagCalls)\n\t}\n}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if cmdOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated test failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
}
