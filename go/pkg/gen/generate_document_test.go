//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGenerateDocument — Funcs, loader, rule, case, provides and internal errors abort; helpers inline or left to the package helper file
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestGenerateDocument(t *testing.T) {
	funcsErr := &ast.Document{Path: "testdata/funcsmod/policy.md", Package: "p", Subject: "p",
		Sees:  []ast.See{{Alias: "c", Package: "calls"}},
		Cases: []ast.Case{{Name: "n", Nodes: []ast.Node{{Name: "x", Using: &ast.Ref{Alias: "c", Name: "Nope"}, Line: 4}}}}}
	loaderErr := &ast.Document{Path: "/p.md", Package: "p", Subject: "list", Defs: []ast.Definition{{Name: "domains", Kind: ast.FileSpecDef, LoadType: "JSON list", FilePath: "x.json", Line: 3}}}
	ruleErr := &ast.Document{Package: "p", Subject: "t", Rules: []ast.InlineRule{{Name: "bad"}}}
	caseErr := &ast.Document{Package: "p", Subject: "t", Cases: []ast.Case{{Name: "c", Execs: []ast.Exec{{Kind: ast.DoExec, Line: 2}}}}}
	providesErr := &ast.Document{Package: "p", Subject: "t", Provides: []ast.Endpoint{{Name: "pay", Runs: []string{"c"}, Line: 4}}}
	internalErr := &ast.Document{Package: "p", Subject: "t", Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "7:00", Line: 9}}}
	for name, doc := range map[string]*ast.Document{"funcs": funcsErr, "loader": loaderErr, "rule": ruleErr, "case": caseErr, "provides": providesErr, "internal": internalErr} {
		if out, err := generateDocument(doc, GenerateOptions{}, true); err == nil || out != "" {
			t.Errorf("%s error: out=%q err=%v", name, out, err)
		}
	}
	ok := &ast.Document{Package: "p", Subject: "t",
		Rules: []ast.InlineRule{{Name: "big", Using: &ast.Ref{Name: "isBig"}}},
		Cases: []ast.Case{{Name: "gate", Nodes: []ast.Node{{Name: "big", Role: ast.GeneralRule}}}}}
	inline, err := generateDocument(ok, GenerateOptions{}, true)
	if err != nil || !strings.Contains(inline, "func tangdownCaseVerdict(") {
		t.Fatalf("inline helpers missing (%v):\n%s", err, inline)
	}
	bare, err := generateDocument(ok, GenerateOptions{}, false)
	if err != nil || strings.Contains(bare, "func tangdown") ||
		!strings.Contains(bare, "tangdownCaseVerdict(gateGraph, ctx)") || !strings.Contains(bare, "func newGateGraph() *tangine.Graph") {
		t.Fatalf("bare file must call but not declare the helpers (%v):\n%s", err, bare)
	}
}
