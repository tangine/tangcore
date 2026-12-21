//ff:func feature=tangdown type=util control=sequence
//ff:what TestNodeRegRefs — fn root (unless the node's own name), with terms incl. the rule's, tangine for a level
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestNodeRegRefs(t *testing.T) {
	idx := identIndex{defArg: map[string]string{"limit": "limitSpec"}, rules: map[string]ast.InlineRule{"r": {With: []string{"limit"}}}, cases: map[string]bool{}}
	got := nodeRegRefs(ast.Node{Name: "r", With: []string{"other term"}, Level: ast.LevelFail}, idx)
	if want := []string{"otherTerm", "limitSpec", "tangine"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = nodeRegRefs(ast.Node{Name: "b", Using: &ast.Ref{Alias: "m", Name: "f"}}, idx)
	if want := []string{"m"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
