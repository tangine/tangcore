//ff:func feature=tango type=parser control=sequence
//ff:what TestApplyCaseChild — tests applyCaseChild for require/node/attack success branches, the exec rejection (a case only judges), plus the unrecognized fallback
package parser

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestApplyCaseChild(t *testing.T) {
	t.Run("RequireSuccess", func(t *testing.T) {
		c := &ast.Case{}
		err := applyCaseChild(c, item{Text: "`amount` is required", Line: 1}, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(c.Requires) != 1 || c.Requires[0].Field != "amount" {
			t.Fatalf("expected Requires to contain amount, got %+v", c.Requires)
		}
	})

	t.Run("NodeSuccess", func(t *testing.T) {
		c := &ast.Case{}
		err := applyCaseChild(c, item{Text: "`n1` is a general rule", Line: 3}, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(c.Nodes) != 1 || c.Nodes[0].Name != "n1" {
			t.Fatalf("expected Nodes to contain n1, got %+v", c.Nodes)
		}
	})

	t.Run("AttackSuccess", func(t *testing.T) {
		c := &ast.Case{}
		err := applyCaseChild(c, item{Text: "don't `target` when `attacker`", Line: 5}, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(c.Attacks) != 1 || c.Attacks[0].Target != "target" || c.Attacks[0].Attacker != "attacker" {
			t.Fatalf("expected Attacks to contain target/attacker, got %+v", c.Attacks)
		}
	})

	t.Run("ExecRejected", func(t *testing.T) {
		for _, text := range []string{"do `act1` when `node1`", "undo `act1` when `node1`", "run `other` when `node1`"} {
			c := &ast.Case{Name: "c1"}
			err := applyCaseChild(c, item{Text: text, Line: 7}, "test.md")
			if err == nil || !strings.Contains(err.Error(), `test.md:7: case "c1": a case only judges`) {
				t.Fatalf("%q: expected the case-only-judges error, got %v", text, err)
			}
			if len(c.Execs) != 0 {
				t.Fatalf("%q: expected no Execs, got %+v", text, c.Execs)
			}
		}
	})

	t.Run("Unrecognized", func(t *testing.T) {
		c := &ast.Case{}
		err := applyCaseChild(c, item{Text: "some unrecognized statement", Line: 9}, "test.md")
		if err == nil {
			t.Fatal("expected an error for an unrecognized case statement")
		}
		if !strings.Contains(err.Error(), "unrecognized case statement") {
			t.Errorf("expected unrecognized statement error, got %v", err)
		}
	})
}
