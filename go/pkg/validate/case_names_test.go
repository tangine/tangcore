//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseNames — case names in declaration order
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseNames(t *testing.T) {
	doc := &ast.Document{Cases: []ast.Case{{Name: "z"}, {Name: "a"}}}
	if got := caseNames(doc); !reflect.DeepEqual(got, []string{"z", "a"}) {
		t.Fatalf("got %v", got)
	}
}
