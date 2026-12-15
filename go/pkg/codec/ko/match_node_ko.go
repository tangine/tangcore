//ff:func feature=tango type=parser control=sequence
//ff:what matchNodeKo — match a case node registration against nodePatKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// matchNodeKo matches a case node registration against nodePatKo:
// `X` 는 [기준·근거·가중치·보고 관형절] [FUNC 쓰는 | `Y` 판정 쓰는] (일반|반박|예외) 규칙이다.
// The captured clauses are read by nodeFromCapsKo.
func matchNodeKo(toks []tokKo, it scan.Item, path string) (ast.Node, error) {
	caps, ok := matchPatternKo(nodePatKo, toks)
	if !ok {
		return ast.Node{}, errAtKo(path, it.No, diag.CodeSyntax, "expected '`이름` 은 [관형절, …] [`함수` 쓰는 | `사안` 판정 쓰는] (일반|반박|예외) 규칙이다', got %q", tokensTextKo(toks))
	}
	n, err := nodeFromCapsKo(caps, it, path)
	n.Role, _ = parseRoleKo(caps["role"][0].Text)
	if err != nil || len(caps["list"]) == 0 {
		return n, err
	}
	key, sub, _, err := parseCtxRefKo(caps["list"][0].Text, it.No, path)
	if err != nil || sub != "" {
		return n, errAtKo(path, it.No, diag.CodeSyntax, "한정사에는 한 단계의 목록 키가 필요합니다")
	}
	mode := "all"
	if len(caps["any"]) != 0 {
		mode = "any"
	}
	n.Quantifier = &ast.Iteration{Mode: mode, List: key, Item: caps[mode][0].Parts[0], Line: it.No}
	if n.Quantifier.Item == "judgments" {
		return n, errAtKo(path, it.No, diag.CodeArgBlock, "judgments is read-only")
	}
	return n, nil
}
