//ff:func feature=tangdown type=util control=sequence
//ff:what TestDeclaredNames — definitions, rules, cases and endpoints in section order with their kinds and lines
package registry

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDeclaredNames(t *testing.T) {
	if got := declaredNames(&ast.Document{}); got != nil {
		t.Fatalf("empty document: %v", got)
	}
	d := &ast.Document{
		Cases:    []ast.Case{{Name: "c", Line: 9}},
		Rules:    []ast.InlineRule{{Name: "r", Line: 5}},
		Defs:     []ast.Definition{{Name: "d", Line: 2}},
		Provides: []ast.Endpoint{{Name: "e", Line: 12}},
	}
	want := []declaredName{{"definition", "d", ast.Span{Line: 2}}, {"rule", "r", ast.Span{Line: 5}}, {"case", "c", ast.Span{Line: 9}}, {"endpoint", "e", ast.Span{Line: 12}}}
	if got := declaredNames(d); !reflect.DeepEqual(got, want) {
		t.Fatalf("declaredNames = %v, want %v", got, want)
	}
}
