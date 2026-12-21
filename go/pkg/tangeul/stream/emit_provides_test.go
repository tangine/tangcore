//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestEmitProvides — dispatches endpoint decl, require, run, check and rejects a do statement and an unknown slotKind
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitProvides walks every path emitProvides routes: a one-element path
// (endpoint declaration), and each Path[1] slotKind (0 require, 1 run edge,
// 2 check edge, 3 do statement — an explicit error, since TOULMIN has no slot for
// it — and an unrecognized slotKind, a hard error). Every switch arm
// here is a bare `return someEmitter(...)` statement, so it is fully covered
// regardless of whether the delegated emitter itself succeeds.
func TestEmitProvides(t *testing.T) {
	span := tangine.Span{}

	cases := []struct {
		name    string
		ref     doc.StmtRef
		elem    any
		wantErr bool
	}{
		{"endpoint decl", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0}}, ast.Endpoint{Name: "ep"}, false},
		{"require", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 0, 0}}, ast.Require{Field: "f"}, false},
		{"run edge", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 1, 0}}, "target", false},
		{"check edge", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 2, 0}}, "target", false},
		{"do statement", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 3, 0}}, ast.Exec{Kind: ast.DoExec, Node: "target"}, true},
		{"unknown slotKind", doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{0, 4, 0}}, "x", true},
	}

	check := func(t *testing.T, ref doc.StmtRef, elem any, wantErr bool) {
		tt := &tidTable{
			byRef:       map[string]tangine.TID{},
			aliasByName: map[string]tangine.TID{},
			caseByName:  map[string]tangine.TID{"target": 9},
			nodeByCase:  map[string]tangine.TID{},
		}
		e := &enc{tt: tt, wire: testWire, next: 100, ast: &ast.Document{Provides: []ast.Endpoint{{Name: "ep"}}}}
		_, err := emitProvides(e, ref, elem, span)
		if wantErr && err == nil {
			t.Fatalf("emitProvides(%+v): expected error, got nil", ref)
		}
		if !wantErr && err != nil {
			t.Fatalf("emitProvides(%+v): %v", ref, err)
		}
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.ref, c.elem, c.wantErr) })
	}
}
