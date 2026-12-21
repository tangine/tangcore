//ff:func feature=tangdown type=util control=sequence
//ff:what TestDefNamedItems — term, SpecRef and fields
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDefNamedItems(t *testing.T) {
	got := defNamedItems([]ast.Definition{{Name: "d", Line: 1, SpecRef: &ast.Ref{Alias: "m", Name: "F"}, Fields: []ast.Field{{Name: "x", Line: 2}}}})
	want := []namedItem{{"Definitions term", "d", ast.Span{Line: 1}}, {"spec reference alias", "m", ast.Span{Line: 1}}, {"spec reference", "F", ast.Span{Line: 1}}, {"field name", "x", ast.Span{Line: 2}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
