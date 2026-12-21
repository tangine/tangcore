//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what ruleAnchorsKo — parse 규칙 entries and anchor each whole subtree as {Rules, [ri]}
package ko

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// ruleAnchorsKo parses each non-struck 규칙 item into an ast.InlineRule
// (ruleSettledKo) and anchors
// the whole head-plus-nested-condition subtree as a single StmtBlock with ref
// {Rules, [ri]} (README contract §2 — the subtree never anchors deeper). Every
// problem is collected. Struck items become prose via mergeProseKo.
func ruleAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		rule, err := ruleSettledKo(it, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		endOff := absorbRuleSubtreeKo(it)
		anchors = append(anchors, doc.Block{
			Kind: doc.StmtBlock,
			Span: doc.Span{Off: it.Span.Off, Len: endOff - it.Span.Off},
			Ref:  doc.StmtRef{Sec: tangine.SectionRules, Path: []int{len(a.Rules)}},
		})
		a.Rules = append(a.Rules, rule)
	}
	return anchors, errors.Join(errs...)
}
