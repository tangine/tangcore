//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckDuplicateNodeNames — tests checkDuplicateNodeNames for empty, unique, and duplicate-name branches across cases via subtests
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckDuplicateNodeNames(t *testing.T) {
	t.Run("NoCases", func(t *testing.T) {
		doc := &ast.Document{}
		errs := checkDuplicateNodeNames(doc)
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("Unique", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{
					Name: "x",
					Nodes: []ast.Node{
						{Name: "a", Line: 1},
						{Name: "b", Line: 2},
					},
				},
			},
		}
		errs := checkDuplicateNodeNames(doc)
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("DuplicateAcrossMultipleCases", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{
					Name: "x",
					Nodes: []ast.Node{
						{Name: "a", Line: 1},
						{Name: "a", Line: 3},
					},
				},
				{
					Name: "y",
					Nodes: []ast.Node{
						{Name: "b", Line: 5},
					},
				},
			},
		}
		errs := checkDuplicateNodeNames(doc)
		if len(errs) != 1 {
			t.Fatalf("expected 1 error, got %v", errs)
		}
		if got, want := errs[0].Error(), `:3: case "x": duplicate node name "a" (first declared at line 1)`; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
