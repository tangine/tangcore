//ff:func feature=tango type=util control=sequence
//ff:what TestTermsNamedItems — each term labelled at the given line
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestTermsNamedItems(t *testing.T) {
	if got := termsNamedItems("with term", []string{"a", "b"}, ast.Span{Line: 3}); !reflect.DeepEqual(got, []namedItem{{"with term", "a", ast.Span{Line: 3}}, {"with term", "b", ast.Span{Line: 3}}}) {
		t.Fatalf("got %v", got)
	}
}
