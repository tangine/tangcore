//ff:func feature=tangdown type=util control=sequence
//ff:what emitEndpointDecl — encode a `provides x` endpoint as an Endpoint node with a name label
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitEndpointDecl encodes an endpoint declaration as an Endpoint node and its
// name label. Its requires/runs/checks are separate statements routed by this
// endpoint's TID as the edge src.
func emitEndpointDecl(e *enc, ref doc.StmtRef, ep ast.Endpoint, span tangine.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeEndpoint, Span: span})
	appendLabel(e, &pre, &body, self, ep.Name, span)
	return append(pre, body...), nil
}
