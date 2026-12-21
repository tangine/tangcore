//ff:func feature=tangdown type=util control=sequence
//ff:what emitStructField — encode a struct `has` field (Field node + name/type labels + has edge)
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitStructField encodes a struct definition's `has f as Type` line: a Field
// node with name and type labels, and a has Edge from its owning Term node.
func emitStructField(e *enc, ref doc.StmtRef, f ast.Field, span tangine.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	termTID := e.tt.byRef[tidKey(doc.StmtRef{Sec: tangine.SectionDefinitions, Path: ref.Path[:1]})]
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeField, Span: span})
	appendLabel(e, &pre, &body, self, f.Name, span)
	appendLabel(e, &pre, &body, self, f.Type, span)
	appendEdge(e, &body, tangine.EdgePacket{Prop: tangine.PropHas, Src: tangine.TID(termTID), DstTID: tangine.TID(self), Span: span})
	return append(pre, body...), nil
}
