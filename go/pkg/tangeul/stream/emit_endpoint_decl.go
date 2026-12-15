//ff:func feature=tango type=util control=sequence
//ff:what emitEndpointDecl — encode a `provides x` endpoint as an Endpoint node with a name label
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// emitEndpointDecl encodes an endpoint declaration as an Endpoint node and its
// name label. Its requires/runs/checks are separate statements routed by this
// endpoint's TID as the edge src.
func emitEndpointDecl(e *enc, ref doc.StmtRef, ep ast.Endpoint, span toulmin.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, toulmin.NodePacket{TID: toulmin.TID(self), Type: toulmin.NodeEndpoint, Span: span})
	appendLabel(e, &pre, &body, self, ep.Name, span)
	return append(pre, body...), nil
}
