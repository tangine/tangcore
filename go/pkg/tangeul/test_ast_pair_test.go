//ff:func feature=tango type=util control=sequence
//ff:what astPair — load a fixture's AST twice: direct text-parse vs golden .geul reload
package tangeul

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// astPair returns the two ASTs the Phase 008 step-1 parity tests compare: the
// "old" path (parser.Parse over the authored .md, the pre-TANGEUL text route,
// reduced by judgmentOnly since the stream cannot carry provides do statements) and
// the "new" path (tangeul.Load over the frozen golden .geul). Both are returned
// unnormalized — Document.Path differs (.md vs .geul) and Line differs (Load
// leaves 0), so callers normalize per their comparison (EqualIgnoringLine for the
// AST, normalizeLoc for validate messages). Parity fixtures are transfer and
// access; americano is excluded (see TestGoldenRegen for the reason).
func astPair(t *testing.T, name string) (old, loaded *ast.Document) {
	t.Helper()
	md := filepath.Join("..", "parser", "testdata", name+".md")
	parsed, err := parser.Parse(md)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	old = judgmentOnly(parsed)
	d, err := Load(filepath.Join("testdata", name+".geul"))
	if err != nil {
		t.Fatalf("load golden %s: %v", name, err)
	}
	return old, d.AST
}
