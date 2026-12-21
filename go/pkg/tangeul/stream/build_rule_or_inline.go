//ff:func feature=tangdown type=util control=sequence
//ff:what buildRuleOrInline — a rule node inside a case is a case node, outside it is a Rules rule
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildRuleOrInline routes a Rule node by context: with an open case it is a
// case rule node (appendCaseNode); with no open case it is a Rules host rule
// carrying its function, `with` specs and `grounded on` facts.
func buildRuleOrInline(d *dec, p tangine.NodePacket, name string, labels map[tangine.TID][]string) (doc.StmtRef, error) {
	if d.curCase >= 0 {
		return appendCaseNode(d, p, name, labels)
	}
	with, grounds, err := nodeTexts(d, p)
	if err != nil {
		return doc.StmtRef{}, err
	}
	r := ast.InlineRule{Name: name, With: with, Grounds: grounds}
	if p.Func != nil {
		ref, err := resolveFuncRef(d, p.Func.Alias)
		if err != nil {
			return doc.StmtRef{}, err
		}
		r.Using = &ref
	}
	idx := len(d.ast.Rules)
	d.ast.Rules = append(d.ast.Rules, r)
	return doc.StmtRef{Sec: tangine.SectionRules, Path: []int{idx}}, nil
}
