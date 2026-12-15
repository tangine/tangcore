//ff:func feature=tango type=parser control=selection
//ff:what hostRuleItemKo — match a 규칙 host declaration ('`n` 은 … `별칭`.`함수` 쓰는 규칙이다') against hostRulePatKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// hostRuleItemKo parses a 규칙 entry ending in 규칙이다 as a host-function rule
// declaration (hostRulePatKo): `n` 은 [기준·근거 관형절] FUNC 쓰는 규칙이다. ok
// is false when the entry does not end in 규칙이다 (a condition rule). A
// checking clause, a weight, or a level belongs to a case binding (TGP-024),
// and a declaration takes no nested items.
func hostRuleItemKo(it scan.Item, path string) (ast.InlineRule, bool, error) {
	toks, err := blockToksKo(it, path)
	if err != nil || lastWordKo(toks) != "규칙이다" {
		return ast.InlineRule{}, false, nil
	}
	caps, ok := matchPatternKo(hostRulePatKo, toks)
	if !ok {
		return ast.InlineRule{}, true, errAtKo(path, it.No, diag.CodeSyntax, "expected '`이름` 은 [기준·근거 관형절] `별칭`.`함수` 쓰는 규칙이다', got %q", tokensTextKo(toks))
	}
	n, err := nodeFromCapsKo(caps, it, path)
	switch {
	case err != nil:
	case n.Using == nil:
		err = errAtKo(path, it.No, diag.CodeOwnership, "rule declaration requires a host function, not a checking case")
	case n.Qualified != nil || n.Level != ast.LevelUnset:
		err = errAtKo(path, it.No, diag.CodeOwnership, "weight and level belong to a case binding")
	default:
		err = noChildrenKo(it, path)
	}
	if err != nil {
		return ast.InlineRule{}, true, err
	}
	return ast.InlineRule{Name: n.Name, Using: n.Using, With: n.With, Args: n.Args, Grounds: n.Grounds,
		Line: n.Line, Col: n.Col, EndLine: n.EndLine, EndCol: n.EndCol, NameSpan: n.NameSpan}, true, nil
}
