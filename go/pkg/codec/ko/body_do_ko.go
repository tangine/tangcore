//ff:func feature=tango type=parser control=sequence
//ff:what bodyDoKo — parse an 업무/내부 body item as a do statement (진행한다·판정한다·되돌린다 rejected)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// bodyDoKo parses it, an item of an 업무 or 내부 body (owner is the message
// prefix, e.g. `업무 "x"`), as a do statement (한다/쓴다, parseExecKo). A body
// never calls a case explicitly — naming a case in a do statement's condition is
// the judgment — so 진행한다/판정한다 is an error; 되돌린다 (undo) is recognized
// but not accepted; anything else is unrecognized.
func bodyDoKo(it scan.Item, owner, path string) (ast.Exec, error) {
	if _, _, ok, _ := parseRunCheckKo(it, path); ok {
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeRemovedForm, "%s: 진행한다·판정한다는 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다", owner)
	}
	exec, ok, err := parseExecKo(it, path)
	if err != nil {
		return ast.Exec{}, err
	}
	if !ok {
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeUnknownStatement, "%s: 알 수 없는 문장: %q", owner, it.Text)
	}
	if exec.Kind != ast.DoExec {
		return ast.Exec{}, errAtKo(path, it.No, diag.CodeRemovedForm, "%s: 되돌린다는 본문에서 받지 않는다", owner)
	}
	return exec, nil
}
