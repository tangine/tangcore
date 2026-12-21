//ff:func feature=tangdown type=util control=sequence
//ff:what emitSee — encode a `see a from path` as an Alias node with name label and importedFrom edge
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitSee encodes a package reference as an Alias node (§5.4): its name label is
// the alias, and an importedFrom Edge binds it to the package path carried as a
// Text payload.
func emitSee(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	see := elem.(ast.See)
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeAlias, Span: span})
	appendLabel(e, &pre, &body, self, see.Alias, span)
	pathTID := addText(e, &pre, see.Package)
	appendEdge(e, &body, tangine.EdgePacket{Prop: tangine.PropImportedFrom, Src: tangine.TID(self), DstTID: tangine.TID(pathTID), Span: span})
	return append(pre, body...), nil
}
