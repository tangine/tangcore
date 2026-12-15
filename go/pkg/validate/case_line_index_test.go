//ff:func feature=tango type=validator control=sequence
//ff:what TestCaseLineIndex — tests caseLineIndex for empty-cases and multiple-cases branches
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCaseLineIndex(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		doc := &ast.Document{}
		idx := caseLineIndex(doc)
		if len(idx) != 0 {
			t.Fatalf("expected empty index, got %v", idx)
		}
	})

	t.Run("Multiple", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{
				{Name: "x", Line: 3},
				{Name: "y", Line: 7},
			},
		}
		idx := caseLineIndex(doc)
		want := map[string]ast.Span{"x": {Line: 3}, "y": {Line: 7}}
		if !reflect.DeepEqual(idx, want) {
			t.Fatalf("expected idx=%v, got %v", want, idx)
		}
	})
}
