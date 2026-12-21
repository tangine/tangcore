//ff:func feature=tangdown type=validator control=sequence
//ff:what TestInternalIdentEntries — one runner/handler identifier per Internal entry, carrying the document name
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestInternalIdentEntries(t *testing.T) {
	doc := &ast.Document{Subject: "shop", Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Line: 4}, {Kind: ast.EveryTick, Execs: []ast.Exec{{Node: "c"}}, Line: 5}}}
	want := []goIdentEntry{{"onShopStart0", "internal entry #1", ast.Span{Line: 4}}, {"tickShopC1", "internal entry #2", ast.Span{Line: 5}}}
	if got := internalIdentEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
