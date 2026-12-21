//ff:func feature=tangdown type=util control=sequence
//ff:what emitCaseDecl — encode an `in case of x` declaration as a Case node with a name label
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitCaseDecl encodes a case declaration as a Case node and its name label. The
// enclosing CASE_BEGIN/END controls (emitted by WriteDoc) bound the case body.
func emitCaseDecl(e *enc, ref doc.StmtRef, c ast.Case, span tangine.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeCase, Span: span})
	appendLabel(e, &pre, &body, self, c.Name, span)
	return append(pre, body...), nil
}
