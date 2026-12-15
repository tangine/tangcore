//ff:func feature=tango type=util control=sequence
//ff:what emitInternalDecl — encode a tango:Internal trigger head (`on`/`every … until`)
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// emitInternalDecl encodes the head line of a tango:Internal entry as a Trigger
// node whose role bits carry the InternalKind. A single label holds the `on`
// event (OnEvent) or the `every` interval (EveryTick) source verbatim; an
// EveryTick with an `until` condition adds an until Edge to that case.
func emitInternalDecl(e *enc, ref doc.StmtRef, in ast.Internal, span toulmin.Span) ([]core.Word, error) {
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	appendNode(e, &body, toulmin.NodePacket{TID: toulmin.TID(self), Type: toulmin.NodeTrigger, Role: toulmin.RoleCode(in.Kind), Span: span})
	head := in.Event
	if in.Kind == ast.EveryTick {
		head = in.Interval
	}
	appendLabel(e, &pre, &body, self, head, span)
	if in.Kind == ast.EveryTick && in.Until != "" {
		dst, ok := e.tt.caseByName[in.Until]
		if !ok {
			return nil, fmt.Errorf("tangeul/stream: internal until references undeclared case %q", in.Until)
		}
		appendEdge(e, &body, toulmin.EdgePacket{Prop: toulmin.PropUntil, Src: toulmin.TID(self), DstTID: toulmin.TID(dst), Span: span})
	}
	return append(pre, body...), nil
}
