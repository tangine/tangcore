//ff:func feature=tangdown type=util control=sequence
//ff:what TestCollectNamedItems — Subject, See, Definitions, Rules, cases, endpoints in section order
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCollectNamedItems(t *testing.T) {
	doc := &ast.Document{
		Package: "p", Subject: "s",
		Sees:     []ast.See{{Alias: "m", Package: "x/m", Line: 1}},
		Defs:     []ast.Definition{{Name: "d", Line: 2}},
		Rules:    []ast.InlineRule{{Name: "r", Line: 3}},
		Cases:    []ast.Case{{Name: "c", Line: 4}},
		Provides: []ast.Endpoint{{Name: "e", Line: 5, Requires: []ast.Require{{Field: "f", Line: 6}}}},
	}
	want := []namedItem{{"Subject", "s", ast.Span{Line: 0}}, {"See alias", "m", ast.Span{Line: 1}}, {"See package", "x/m", ast.Span{Line: 1}}, {"Definitions term", "d", ast.Span{Line: 2}},
		{"Rules entry", "r", ast.Span{Line: 3}}, {"case name", "c", ast.Span{Line: 4}}, {"Endpoint name", "e", ast.Span{Line: 5}}, {"required field", "f", ast.Span{Line: 6}}}
	if got := collectNamedItems(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
