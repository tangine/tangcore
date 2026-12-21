//ff:func feature=tangdown type=util control=sequence
//ff:what emitRuleNode — encode an in-case rule node (role, using, checking, with, qualifier, label); rule arguments are rejected
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/codebook"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitRuleNode encodes a case rule node: its role, its crisp reporting level, an
// F_FUNC warrant reference materialized as a Func node, an F_CHECK checked case,
// F_WITH/F_GROUNDS name TEXTs, an F_QUAL qualifier, and its name label. An undeclared
// `checking` case is a hard error, and so is an alias-qualified (cross-document)
// one: the GEUL TOULMIN NODE F_CHECK field is a REF to a case record of the same
// document, so there is no slot for another document's case. A node carrying
// {…} rule arguments (Args) is an error too: the stream has no slot for them.
func emitRuleNode(e *enc, ref doc.StmtRef, n ast.Node, span tangine.Span) ([]core.Word, error) {
	if len(n.Args) > 0 {
		return nil, fmt.Errorf("tangeul/stream: node %q: rule arguments cannot be encoded: GEUL TOULMIN has no slot for rule arguments", n.Name)
	}
	self := e.tt.byRef[tidKey(ref)]
	role, err := codebook.RoleFromAST(n.Role)
	if err != nil {
		return nil, err
	}
	level, err := codebook.LevelFromAST(n.Level)
	if err != nil {
		return nil, err
	}
	p := tangine.NodePacket{TID: tangine.TID(self), Type: tangine.NodeRule, Role: role, Level: level, Span: span}
	var pre, body []core.Word
	if err := attachRuleAttrs(e, &pre, &body, n.Using, n.With, n.Grounds, span, &p); err != nil {
		return nil, err
	}
	if n.Quantifier != nil {
		return nil, fmt.Errorf("tangeul/stream: quantified checking cannot be encoded in GEUL")
	}
	if n.Checking != nil {
		if n.Checking.Alias != "" {
			return nil, fmt.Errorf("tangeul/stream: node %q: alias-qualified checking `%s`.`%s` cannot be encoded: GEUL TOULMIN F_CHECK carries a same-document case REF only", n.Name, n.Checking.Alias, n.Checking.Name)
		}
		dst, ok := e.tt.caseByName[n.Checking.Name]
		if !ok {
			return nil, fmt.Errorf("tangeul/stream: node %q: `checking` references undeclared case %q", n.Name, n.Checking.Name)
		}
		p.Flags |= tangine.NodeFlagCheck
		ct := tangine.TID(dst)
		p.Check = &ct
	}
	if n.Qualified != nil {
		v, err := tangine.VFixFromFloat(*n.Qualified)
		if err != nil {
			return nil, err
		}
		p.Flags |= tangine.NodeFlagQual
		p.Qual = &v
	}
	appendNode(e, &body, p)
	appendLabel(e, &pre, &body, self, n.Name, span)
	return append(pre, body...), nil
}
