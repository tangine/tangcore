//ff:func feature=tangdown type=util control=sequence
//ff:what emitSubject — encode the Subject declaration as a Namespace node with document and package name labels
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitSubject encodes `this document is d of p` as a Namespace node (§5.4) with
// two labels in a fixed order: the document name first (the node's name, as for
// every node), then the package name.
func emitSubject(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	s := elem.(doc.Subject)
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeNamespace, Span: span})
	appendLabel(e, &pre, &body, self, s.Name, span)
	appendLabel(e, &pre, &body, self, s.Package, span)
	return append(pre, body...), nil
}
