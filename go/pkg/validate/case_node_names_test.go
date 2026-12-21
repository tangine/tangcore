//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseNodeNames — node names of a case in declaration order
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseNodeNames(t *testing.T) {
	c := ast.Case{Nodes: []ast.Node{{Name: "k"}, {Name: "b"}}}
	if got := caseNodeNames(c); !reflect.DeepEqual(got, []string{"k", "b"}) {
		t.Fatalf("got %v", got)
	}
}
