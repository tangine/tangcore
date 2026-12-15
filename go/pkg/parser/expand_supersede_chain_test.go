//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestExpandSupersedeChain — every earlier→later pair in order with its own names' spans and the item's position; only the first edge carries the chain copy
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestExpandSupersedeChain(t *testing.T) {
	names := []string{"A", "B", "C", "D"}
	spans := []ast.Span{{Line: 7, Col: 1}, {Line: 7, Col: 2}, {Line: 7, Col: 3}, {Line: 7, Col: 4}}
	edges := expandSupersedeChain(names, spans, item{Text: "x", Line: 7, Col: 5})
	want := [][2]string{{"A", "B"}, {"A", "C"}, {"A", "D"}, {"B", "C"}, {"B", "D"}, {"C", "D"}}
	if len(edges) != len(want) {
		t.Fatalf("len = %d, want %d", len(edges), len(want))
	}
	for i, pair := range want {
		if edges[i].Superseder != pair[0] || edges[i].Superseded != pair[1] || edges[i].Line != 7 || edges[i].Col != 5 || edges[i].EndCol != 6 {
			t.Fatalf("edge[%d] = %+v, want %v", i, edges[i], pair)
		}
		if edges[i].SupersederSpan.Col != int(pair[0][0]-'A')+1 || edges[i].SupersededSpan.Col != int(pair[1][0]-'A')+1 {
			t.Fatalf("edge[%d] spans = %+v %+v, want the spans of its own names", i, edges[i].SupersederSpan, edges[i].SupersededSpan)
		}
		if i > 0 && edges[i].Chain != nil {
			t.Fatalf("edge[%d] must not carry the chain", i)
		}
	}
	if !reflect.DeepEqual(edges[0].Chain, names) {
		t.Fatalf("chain = %v", edges[0].Chain)
	}
	names[0] = "Z"
	if edges[0].Chain[0] != "A" {
		t.Fatal("chain must be a copy of the input names")
	}
	if got := expandSupersedeChain([]string{"solo"}, []ast.Span{{}}, item{Line: 1}); len(got) != 0 {
		t.Fatalf("single name = %+v, want no edges", got)
	}
}
