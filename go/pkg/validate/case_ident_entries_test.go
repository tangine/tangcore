//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCaseIdentEntries — three package identifiers per named case, none for a nameless one
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseIdentEntries(t *testing.T) {
	doc := &ast.Document{Cases: []ast.Case{{Name: "출금 가능", Line: 3}, {Name: "出金"}}}
	got := caseIdentEntries(doc)
	o := `case "출금 가능"`
	want := []goIdentEntry{{"newChulgeumGaneungGraph", o, ast.Span{Line: 3}}, {"chulgeumGaneungGraph", o, ast.Span{Line: 3}}, {"CheckingChulgeumGaneung", o, ast.Span{Line: 3}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
