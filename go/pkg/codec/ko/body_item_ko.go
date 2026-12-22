//ff:func feature=tangdown type=parser control=selection
//ff:what bodyItemKo — parse an 업무/내부 body item as a do statement by its sentence-final keyword (진행한다·판정한다·되돌린다 rejected)
package ko

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// bodyItemKo parses an 업무 or 내부 body item (owner names which in messages).
// The sentence-final keyword selects the form (execFinalKo): a do statement
// is matched against doPatKo (matchDoKo); 진행한다·판정한다 and 되돌린다 are
// removed forms; any other ending is an unknown statement.
func bodyItemKo(it scan.Item, owner, path string) (ast.Exec, error) {
	if m := systemRun.FindStringSubmatch(it.Text); m != nil {
		return ast.Exec{SystemAlias: m[1], System: m[2], Line: it.No, Col: it.Col}, nil
	}
	toks, err := blockToksKo(it, path)
	if err != nil {
		return ast.Exec{}, err
	}
	switch execFinalKo[lastWordKo(toks)] {
	case "do":
		return matchDoKo(toks, it, path)
	case "run", "check":
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeRemovedForm, "%s: 진행한다·판정한다는 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다", owner)
	case "undo":
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeRemovedForm, "%s: 되돌린다는 본문에서 받지 않는다", owner)
	default:
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeUnknownStatement, "%s: 알 수 없는 문장: %q", owner, it.Text)
	}
}
