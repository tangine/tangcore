//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestEmitStmt — dispatches every section code to its emitter and rejects an unknown section
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitStmt walks every ref.Sec case emitStmt routes on: Subject, See,
// Definitions, Rules, Cases, Provides, Internal, and an unrecognized section
// code (a hard error). Each case is a bare `return someEmitter(...)`
// statement, so every switch arm is fully covered as soon as it is reached.
func TestEmitStmt(t *testing.T) {
	span := tangine.Span{}

	cases := []struct {
		name    string
		ref     doc.StmtRef
		elem    any
		wantErr bool
	}{
		{"subject", doc.StmtRef{Sec: tangine.SectionSubject}, doc.Subject{Package: "p", Name: "sys"}, false},
		{"see", doc.StmtRef{Sec: tangine.SectionSee, Path: []int{0}}, ast.See{Alias: "a", Package: "p"}, false},
		{"definitions", doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{0}}, ast.Definition{Name: "n", Kind: ast.StructDef}, false},
		{"rules", doc.StmtRef{Sec: tangine.SectionRules, Path: []int{0}}, ast.InlineRule{Name: "r", Using: &ast.Ref{Name: "f"}}, false},
		{"cases", doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0}}, ast.Case{Name: "c"}, false},
		{"provides", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0}}, ast.Endpoint{Name: "e"}, false},
		{"internal", doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{0}}, ast.Internal{Kind: ast.OnEvent, Event: "ev"}, false},
		{"unknown section", doc.StmtRef{Sec: tangine.SectionCode(99)}, nil, true},
	}

	check := func(t *testing.T, ref doc.StmtRef, elem any, wantErr bool) {
		e := &enc{tt: &tidTable{
			byRef:       map[string]tangine.TID{},
			aliasByName: map[string]tangine.TID{},
			caseByName:  map[string]tangine.TID{},
			nodeByCase:  map[string]tangine.TID{},
		}, wire: testWire, next: 100}
		_, err := emitStmt(e, ref, elem, span)
		if wantErr && err == nil {
			t.Fatalf("emitStmt(%+v): expected error, got nil", ref)
		}
		if !wantErr && err != nil {
			t.Fatalf("emitStmt(%+v): %v", ref, err)
		}
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.ref, c.elem, c.wantErr) })
	}
}
