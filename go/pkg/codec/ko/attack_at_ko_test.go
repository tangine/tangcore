//ff:func feature=tango type=parser control=sequence
//ff:what TestAttackAtKo — attackAtKo fills attacker, target, their spans and the statement position
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestAttackAtKo checks every field attackAtKo sets.
func TestAttackAtKo(t *testing.T) {
	it := scan.Item{Text: "`a` 는 `b` 를 반박한다", No: 3, Col: 5}
	caps := map[string][]tokKo{
		"attacker": {{Kind: tkNameKo, Parts: []string{"a"}, Off: 0, End: 3}},
		"target":   {{Kind: tkNameKo, Parts: []string{"b"}, Off: 8, End: 11}},
	}
	a := attackAtKo(ast.Attack{}, caps, it)
	if a.Attacker != "a" || a.Target != "b" || a.AttackerSpan != spanKo(3, 5, 8) || a.TargetSpan != spanKo(3, 13, 16) ||
		a.Line != 3 || a.Col != 5 || a.EndLine != 3 || a.EndCol != 5+len(it.Text) {
		t.Errorf("attackAtKo = %+v", a)
	}
}
