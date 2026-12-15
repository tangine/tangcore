//ff:func feature=tango type=parser control=sequence
//ff:what matchDoKo — match a do statement against doPatKo and build its ast.Exec
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// matchDoKo matches a do statement's tokens against doPatKo:
// [`C` | `별칭`.`C` (면 | 이/가 아니면 | 확신 N% 문턱)] [한 번만] [{…} 로] FUNC (한다 | 해서 {…} 에 쓴다).
// Text outside the pattern — a condition without its 면, a wrong particle in
// place of 면 (`C` 를 `F` 한다), an argument block without 로, a positional
// argument — matches no form and is an error (doMissKo). The captured parts
// are then read: the gate by parseCertaintyKo, the blocks by doBlocksKo.
func matchDoKo(toks []tokKo, it scan.Item, path string) (ast.Exec, error) {
	line := it.No
	caps, ok := matchPatternKo(doPatKo, toks)
	if !ok {
		return ast.Exec{}, doMissKo(toks, line, path)
	}
	ex := ast.Exec{Kind: ast.DoExec, Once: len(caps["once"]) > 0, Unless: len(caps["neg"]) > 0}
	ex.Line, ex.Col, ex.EndLine, ex.EndCol = stmtPosKo(it)
	fn := refAtKo(it, caps["fn"][0])
	ex.Func = &fn
	if c := caps["cond"]; len(c) > 0 {
		cond := refAtKo(it, c[0])
		ex.Node, ex.NodeAlias, ex.CondSpan = cond.Name, cond.Alias, cond.Span
	}
	if p := caps["pct"]; len(p) > 0 {
		cert, err := parseCertaintyKo("확신 "+p[0].Text+"% "+caps["op"][0].Text, line, path)
		if err != nil {
			return ast.Exec{}, err
		}
		ex.Certainty = cert
	}
	var err error
	ex.Args, ex.Outputs, err = doBlocksKo(caps, it, path)
	if err != nil {
		return ast.Exec{}, err
	}
	return ex, nil
}
