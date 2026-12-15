//ff:func feature=tango type=validator control=sequence
//ff:what TestEndpointIdentEntries — exported function per named endpoint, none for a nameless one
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestEndpointIdentEntries(t *testing.T) {
	doc := &ast.Document{Provides: []ast.Endpoint{{Name: "make coffee", Line: 7}, {Name: "中"}}}
	want := []goIdentEntry{{"MakeCoffee", `endpoint "make coffee"`, ast.Span{Line: 7}}}
	if got := endpointIdentEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
