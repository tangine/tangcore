//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what nodeFromCapsKo — build an ast.Node from the captures of nodePatKo/hostRulePatKo
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// nodeFromCapsKo builds the ast.Node of a matched node registration or host
// rule declaration: name, 기준 terms and rule arguments (nodeArgsKo), 근거
// names, 가중치 (unitValueKo), 보고 level, and the FUNC 쓰는 (Using) or
// `Y` 판정 쓰는 (Checking) clause, with the statement position of it and the
// spans of the name, the references and the arguments. The role is the
// caller's.
func nodeFromCapsKo(caps map[string][]tokKo, it scan.Item, path string) (ast.Node, error) {
	line := it.No
	n := ast.Node{Name: caps["name"][0].Parts[0], NameSpan: tokSpanKo(it, caps["name"][0])}
	n.Line, n.Col, n.EndLine, n.EndCol = stmtPosKo(it)
	for _, t := range caps["with"] {
		n.With = append(n.With, t.Parts[0])
	}
	for _, t := range caps["ground"] {
		n.Grounds = append(n.Grounds, t.Parts[0])
	}
	if l := caps["level"]; len(l) > 0 {
		n.Level = ast.LevelReview
		if strings.HasPrefix(l[0].Text, "실패") {
			n.Level = ast.LevelFail
		}
	}
	if f := caps["fn"]; len(f) > 0 {
		ref := refAtKo(it, f[0])
		n.Using = &ref
	}
	if c := caps["check"]; len(c) > 0 {
		ref := refAtKo(it, c[0])
		n.Checking = &ref
	}
	var err error
	if n.Args, err = nodeArgsKo(caps["args"], it, path); err != nil {
		return ast.Node{}, err
	}
	if w := caps["weight"]; len(w) > 0 {
		q, err := unitValueKo(w[0], "가중치", line, path)
		n.Qualified = &q
		return n, err
	}
	return n, nil
}
