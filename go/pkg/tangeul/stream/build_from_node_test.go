//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildFromNode — buildFromNode dispatches every NodeType to its builder and errors on an unknown type
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestBuildFromNode drives every case of buildFromNode's NodeType switch —
// namespace, alias, term, field, rule (both inside and outside a case via
// buildRuleOrInline's own routing is not re-tested here, just the dispatch),
// case, endpoint, trigger — plus the default arm for an unrecognized type, and
// checks that nodeType/nodeName are always recorded first.
func TestBuildFromNode(t *testing.T) {
	labels := map[tangine.TID][]string{1: {"x", "p"}}

	// build runs buildFromNode with the shared labels, failing on error.
	build := func(t *testing.T, d *dec, p tangine.NodePacket) doc.StmtRef {
		t.Helper()
		ref, err := buildFromNode(d, p, labels, nil)
		if err != nil {
			t.Fatalf("buildFromNode: %v", err)
		}
		return ref
	}

	t.Run("namespace", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeNamespace})
		if d.ast.Subject != "x" || d.ast.Package != "p" || ref.Sec != tangine.SectionSubject {
			t.Errorf("Subject=%q Package=%q ref=%+v", d.ast.Subject, d.ast.Package, ref)
		}
	})

	t.Run("alias", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeAlias})
		if len(d.ast.Sees) != 1 || ref.Sec != tangine.SectionSee {
			t.Errorf("Sees=%+v ref=%+v", d.ast.Sees, ref)
		}
	})

	t.Run("term", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeTerm, Role: tangine.RoleCode(ast.ConstDef)})
		if len(d.ast.Defs) != 1 || ref.Sec != tangine.SectionDefinitions {
			t.Errorf("Defs=%+v ref=%+v", d.ast.Defs, ref)
		}
	})

	t.Run("field", func(t *testing.T) {
		// No has/requires edge: buildField errors, but the dispatch itself is
		// what this case is exercising.
		p := tangine.NodePacket{TID: 1, Type: tangine.NodeField}
		if _, err := buildFromNode(newDec(testWire), p, labels, nil); err == nil {
			t.Fatalf("want error propagated from buildField, got nil")
		}
	})

	t.Run("rule", func(t *testing.T) {
		d := newDec(testWire) // curCase == -1 -> inline rule
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeRule})
		if len(d.ast.Rules) != 1 || ref.Sec != tangine.SectionRules {
			t.Errorf("Rules=%+v ref=%+v", d.ast.Rules, ref)
		}
	})

	t.Run("case", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeCase})
		if len(d.ast.Cases) != 1 || d.curCase != 0 || ref.Sec != tangine.SectionCases {
			t.Errorf("Cases=%+v curCase=%d ref=%+v", d.ast.Cases, d.curCase, ref)
		}
		if d.caseByTID[1] != 0 {
			t.Errorf("caseByTID[1] = %d, want 0", d.caseByTID[1])
		}
	})

	t.Run("endpoint", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeEndpoint})
		if len(d.ast.Provides) != 1 || ref.Sec != tangine.SectionProvides {
			t.Errorf("Provides=%+v ref=%+v", d.ast.Provides, ref)
		}
		if d.epByTID[1] != 0 {
			t.Errorf("epByTID[1] = %d, want 0", d.epByTID[1])
		}
	})

	t.Run("trigger", func(t *testing.T) {
		d := newDec(testWire)
		ref := build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeTrigger, Role: tangine.RoleCode(ast.OnEvent)})
		if len(d.ast.Internals) != 1 || ref.Sec != tangine.SectionInternal {
			t.Errorf("Internals=%+v ref=%+v", d.ast.Internals, ref)
		}
	})

	t.Run("unknown node type", func(t *testing.T) {
		if _, err := buildFromNode(newDec(testWire), tangine.NodePacket{TID: 1, Type: tangine.NodeFunc}, labels, nil); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("records nodeType and nodeName regardless of type", func(t *testing.T) {
		d := newDec(testWire)
		build(t, d, tangine.NodePacket{TID: 1, Type: tangine.NodeCase})
		if d.nodeType[1] != tangine.NodeCase || d.nodeName[1] != "x" {
			t.Errorf("nodeType=%v nodeName=%q", d.nodeType[1], d.nodeName[1])
		}
	})
}
