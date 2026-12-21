//ff:func feature=tangdown type=util control=sequence
//ff:what TestReaderUnknownRefs — builders reject owners, Texts and aliases the stream never declared
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestReaderUnknownRefs drives each builder's undeclared-reference error: a
// field's has-owner, a require owner, a see package Text, a definition value
// Text, a function alias, and an evaluates owner. Each used to panic or
// silently attach to entry 0 / an empty string.
func TestReaderUnknownRefs(t *testing.T) {
	d := newDec(testWire)
	d.ast.Defs = []ast.Definition{{}}
	if _, err := buildField(d, 1, "f", nil, []tangine.EdgePacket{{Prop: tangine.PropHas, Src: 9}}); err == nil {
		t.Error("field with undeclared has-owner: want error")
	}
	d.nodeType[9] = tangine.NodeCase
	if _, err := appendRequire(d, 9, ast.Require{Field: "f"}); err == nil {
		t.Error("require with undeclared owner: want error")
	}
	if _, err := buildAlias(d, "s", []tangine.EdgePacket{{Prop: tangine.PropImportedFrom, DstTID: 9}}); err == nil {
		t.Error("see with unknown package Text: want error")
	}
	if _, err := buildTerm(d, 2, "t", 0, []tangine.EdgePacket{{Prop: tangine.PropMeans, DstTID: 9}}); err == nil {
		t.Error("definition with unknown value Text: want error")
	}
	d.funcRef[3] = funcInfo{alias: 9, name: "f"}
	if _, err := resolveFuncRef(d, 3); err == nil {
		t.Error("function with undeclared alias: want error")
	}
	if _, err := buildCheckEdge(d, tangine.EdgePacket{Prop: tangine.PropEvaluates, Src: 9, DstTID: 1}); err == nil {
		t.Error("check with undeclared owner: want error")
	}
}
