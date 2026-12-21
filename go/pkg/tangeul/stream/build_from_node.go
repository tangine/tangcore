//ff:func feature=tangdown type=util control=selection
//ff:what buildFromNode — append the AST element a primary node declares and return its StmtRef
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildFromNode records a primary node's name and type, then dispatches to the
// builder for its NodeType (namespace, alias, term, field, rule, case, endpoint,
// trigger), returning the StmtRef of the AST element it appends. Reference-heavy
// types delegate to helpers that resolve their linking edges via findRel.
func buildFromNode(d *dec, p tangine.NodePacket, labels map[tangine.TID][]string, rel []tangine.EdgePacket) (doc.StmtRef, error) {
	tid := tangine.TID(p.TID)
	name := firstLabel(labels, tid)
	d.nodeType[tid] = p.Type
	d.nodeName[tid] = name

	switch p.Type {
	case tangine.NodeNamespace:
		return buildSubject(d, tid, labels)
	case tangine.NodeAlias:
		return buildAlias(d, name, rel)
	case tangine.NodeTerm:
		return buildTerm(d, tid, name, p.Role, rel)
	case tangine.NodeField:
		return buildField(d, tid, name, labels, rel)
	case tangine.NodeRule:
		return buildRuleOrInline(d, p, name, labels)
	case tangine.NodeCase:
		idx := len(d.ast.Cases)
		d.ast.Cases = append(d.ast.Cases, ast.Case{Name: name})
		d.caseByTID[tid] = idx
		d.curCase = idx
		return doc.StmtRef{Sec: tangine.SectionCases, Path: []int{idx}}, nil
	case tangine.NodeEndpoint:
		idx := len(d.ast.Provides)
		d.ast.Provides = append(d.ast.Provides, ast.Endpoint{Name: name})
		d.epByTID[tid] = idx
		return doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{idx}}, nil
	case tangine.NodeTrigger:
		return buildTrigger(d, tid, name, p.Role, rel)
	default:
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: unexpected primary node type 0x%04X", uint16(p.Type))
	}
}
