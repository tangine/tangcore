//ff:func feature=tangdown type=util control=sequence
//ff:what emitRequire — encode a `<field> is required [as Type]` statement (Field node + requires edge)
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// emitRequire encodes an ast.Require shared by case and endpoint bodies: a Field
// node (self TID), its name label, an optional second label carrying the `as
// Type` spelling verbatim, and a requires Edge from the owner (case or endpoint).
// The owner's node type lets the reader route the field without section context.
func emitRequire(e *enc, r ast.Require, self, owner tangine.TID, span tangine.Span) ([]core.Word, error) {
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeField, Span: span})
	appendLabel(e, &pre, &body, self, r.Field, span)
	if r.Type != "" {
		appendLabel(e, &pre, &body, self, r.Type, span)
	}
	appendEdge(e, &body, tangine.EdgePacket{Prop: tangine.PropRequires, Src: tangine.TID(owner), DstTID: tangine.TID(self), Span: span})
	return append(pre, body...), nil
}
