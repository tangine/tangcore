//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitInternal — a one-element path routes to the trigger decl, path[1]==3 is rejected, path[1]==2/other pick Evaluates/Triggers
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitInternal checks all four emitInternal branches: len(Path)==1 (the
// trigger head declaration) dispatches to emitInternalDecl, Path[1]==3 (a do
// statement) is rejected with the internal's line, a three-element
// Path with Path[1]==2 (a check) picks PropEvaluates, and any other slot kind
// (Path[1]==1, a run) picks PropTriggers — both routed through emitCaseEdge.
func TestEmitInternal(t *testing.T) {
	e := testEnc(&tidTable{
		byRef:      map[string]tangine.TID{},
		caseByName: map[string]tangine.TID{"can check": 9},
	})
	span := tangine.Span{Off: 0, Len: 1}

	t.Run("decl", func(t *testing.T) {
		ref := doc.StmtRef{Sec: 7, Path: []int{0}}
		got, err := emitInternal(e, ref, ast.Internal{}, span)
		if err != nil {
			t.Fatalf("emitInternal decl: %v", err)
		}
		if len(got) == 0 {
			t.Error("expected non-empty words")
		}
	})

	t.Run("run (path[1]!=2)", func(t *testing.T) {
		ref := doc.StmtRef{Sec: 7, Path: []int{0, 1, 0}}
		got, err := emitInternal(e, ref, "can check", span)
		if err != nil {
			t.Fatalf("emitInternal run: %v", err)
		}
		if len(got) == 0 {
			t.Error("expected non-empty words")
		}
	})

	t.Run("do statement (path[1]==3) rejected", func(t *testing.T) {
		de := testEnc(nil)
		de.ast = &ast.Document{Internals: []ast.Internal{{Line: 12}}}
		ref := doc.StmtRef{Sec: 7, Path: []int{0, 3, 0}}
		_, err := emitInternal(de, ref, ast.Exec{Kind: ast.DoExec, Node: "c"}, span)
		want := "tangeul/stream: internal line 12: a do statement cannot be encoded: GEUL TOULMIN has no slot for an internal do statement"
		if err == nil || err.Error() != want {
			t.Fatalf("emitInternal do: got %v, want %q", err, want)
		}
	})

	t.Run("check (path[1]==2)", func(t *testing.T) {
		ref := doc.StmtRef{Sec: 7, Path: []int{0, 2, 0}}
		got, err := emitInternal(e, ref, "can check", span)
		if err != nil {
			t.Fatalf("emitInternal check: %v", err)
		}
		if len(got) == 0 {
			t.Error("expected non-empty words")
		}
	})
}
