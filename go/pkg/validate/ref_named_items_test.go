//ff:func feature=tango type=util control=sequence
//ff:what TestRefNamedItems — nothing for nil, name alone for a local ref, alias then name for a qualified one
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRefNamedItems(t *testing.T) {
	if got := refNamedItems("f", nil, ast.Span{Line: 1}); got != nil {
		t.Fatalf("nil: %v", got)
	}
	if got := refNamedItems("f", &ast.Ref{Name: "n"}, ast.Span{Line: 1}); !reflect.DeepEqual(got, []namedItem{{"f", "n", ast.Span{Line: 1}}}) {
		t.Fatalf("local: %v", got)
	}
	if got := refNamedItems("f", &ast.Ref{Alias: "a", Name: "n"}, ast.Span{Line: 1}); !reflect.DeepEqual(got, []namedItem{{"f alias", "a", ast.Span{Line: 1}}, {"f", "n", ast.Span{Line: 1}}}) {
		t.Fatalf("qualified: %v", got)
	}
}
