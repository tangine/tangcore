//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestEmitAttack — undeclared attacker, undeclared target, and a successful defeat edge
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitAttack drives emitAttack's two undeclared-node hard errors (attacker,
// then target) and the success path where both resolve through nodeByCase.
func TestEmitAttack(t *testing.T) {
	e := testEnc(&tidTable{
		nodeByCase: map[string]tangine.TID{
			nodeKey(0, "a"): 7,
			nodeKey(0, "b"): 8,
		},
	})
	ref := doc.StmtRef{Sec: 5, Path: []int{0, 2, 0}}
	span := tangine.Span{Off: 1, Len: 2}

	cases := []struct {
		name    string
		a       ast.Attack
		wantErr bool
	}{
		{"undeclared attacker", ast.Attack{Attacker: "missing", Target: "b"}, true},
		{"undeclared target", ast.Attack{Attacker: "a", Target: "missing"}, true},
		{"success", ast.Attack{Attacker: "a", Target: "b"}, false},
	}
	for _, c := range cases {
		got, err := emitAttack(e, ref, c.a, span)
		if c.wantErr && err == nil {
			t.Errorf("%s: expected error, got nil", c.name)
		}
		if c.wantErr {
			continue
		}
		if err != nil {
			t.Fatalf("%s: emitAttack: %v", c.name, err)
		}
		if len(got) == 0 {
			t.Errorf("%s: expected non-empty words", c.name)
		}
	}
}
