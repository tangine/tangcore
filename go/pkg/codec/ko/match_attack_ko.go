//ff:func feature=tango type=parser control=sequence
//ff:what matchAttackKo — match '`Y` 면 `X` 무효다' or '`Y` 면 `X` 를 F의 세기로 공격한다'
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// matchAttackKo matches a defeat edge: `Y` 면 `X` 무효다 (attackPatKo, force
// omitted) or `Y` 면 `X` 를 F의 세기로 공격한다 (forceAttackPatKo, force
// recorded even when 1). The attacker comes first; the 면/이면 after it is the
// condition marker and cannot be omitted or replaced (`Y` 와 `X` 무효다 is no
// edge).
func matchAttackKo(toks []tokKo, it scan.Item, path string) (ast.Attack, error) {
	line := it.No
	if caps, ok := matchPatternKo(percentEdgeKO, toks); ok {
		f, e := percentKO(caps["force"][0].Text, line, path)
		return attackAtKo(ast.Attack{Support: lastWordKo(toks) == "지지한다", Percent: true, Force: &f}, caps, it), e
	}
	if lastWordKo(toks) == "지지한다" {
		if caps, ok := matchPatternKo(supportPatKo, toks); ok {
			return attackAtKo(ast.Attack{Support: true}, caps, it), nil
		}
		caps, ok := matchPatternKo(forceSupportPatKo, toks)
		if !ok {
			return ast.Attack{}, errAtKo(path, line, diag.CodeSyntax, "invalid 지지한다 edge: %q", tokensTextKo(toks))
		}
		f, err := unitValueKo(caps["force"][0], "세기", line, path)
		return attackAtKo(ast.Attack{Support: true, Force: &f}, caps, it), err
	}
	if caps, ok := matchPatternKo(attackPatKo, toks); ok {
		return attackAtKo(ast.Attack{}, caps, it), nil
	}
	caps, ok := matchPatternKo(forceAttackPatKo, toks)
	if !ok {
		return ast.Attack{}, errAtKo(path, line, diag.CodeSyntax, "expected '`Y` 면 `X` 무효다' or '`Y` 면 `X` 를 F의 세기로 공격한다', got %q", tokensTextKo(toks))
	}
	f, err := unitValueKo(caps["force"][0], "세기", line, path)
	return attackAtKo(ast.Attack{Force: &f}, caps, it), err
}
