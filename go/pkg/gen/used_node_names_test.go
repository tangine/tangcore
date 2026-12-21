//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestUsedNodeNames — tests usedNodeNames for empty case and attacks; case execs mark nothing (a case only judges)
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestUsedNodeNames(t *testing.T) {
	t.Run("empty case yields empty map", func(t *testing.T) {
		got := usedNodeNames(ast.Case{})
		if len(got) != 0 {
			t.Errorf("expected empty map, got %v", got)
		}
	})

	t.Run("attacks mark both attacker and target", func(t *testing.T) {
		c := ast.Case{Attacks: []ast.Attack{{Attacker: "a", Target: "b"}}}
		got := usedNodeNames(c)
		if !got["a"] || !got["b"] {
			t.Errorf("expected a and b marked used, got %v", got)
		}
		if len(got) != 2 {
			t.Errorf("expected exactly 2 entries, got %d", len(got))
		}
	})

	t.Run("execs do not mark nodes used", func(t *testing.T) {
		c := ast.Case{Execs: []ast.Exec{{Node: "c"}}}
		if got := usedNodeNames(c); len(got) != 0 {
			t.Errorf("expected empty map, got %v", got)
		}
	})
}
