//ff:func feature=tangdown type=util control=sequence
//ff:what emitTermDecl — encode a Definitions term (Term node, role=DefKind, means/sameAs for a const)
package stream

import (
	"encoding/json"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitTermDecl encodes a term declaration as a Term node whose role bits carry
// the DefKind, plus its name label. A const term adds a means Edge to the literal
// value and, when it has an `as` clause, a sameAs Edge to that spec reference
// materialized as a Func node. A struct term's fields are separate statements.
func emitTermDecl(e *enc, ref doc.StmtRef, d ast.Definition, span tangine.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeTerm, Role: tangine.RoleCode(d.Kind), Span: span})
	appendLabel(e, &pre, &body, self, d.Name, span)
	if d.Kind == ast.StructDef {
		return append(pre, body...), nil
	}
	value := d.Value
	if d.Kind == ast.StringListDef {
		encoded, _ := json.Marshal(d.Strings) // a []string always marshals
		value = string(encoded)
	}
	if d.Kind == ast.FileSpecDef {
		encoded, _ := json.Marshal(struct {
			LoadType string `json:"loadType"`
			FilePath string `json:"filePath"`
		}{d.LoadType, d.FilePath}) // two strings always marshal
		value = string(encoded)
	}
	valTID := addText(e, &pre, value)
	appendEdge(e, &body, tangine.EdgePacket{Prop: tangine.PropMeans, Src: tangine.TID(self), DstTID: tangine.TID(valTID), Span: span})
	if d.Kind == ast.ConstDef && d.SpecRef != nil {
		fTID, err := emitFuncRef(e, &pre, &body, *d.SpecRef, span)
		if err != nil {
			return nil, err
		}
		appendEdge(e, &body, tangine.EdgePacket{Prop: tangine.PropSameAs, Src: tangine.TID(self), DstTID: tangine.TID(fTID), Span: span})
	}
	return append(pre, body...), nil
}
