//ff:func feature=tangdown type=validator control=sequence
//ff:what TestKnownCases — the document's own cases, plus the package's when given
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestKnownCases(t *testing.T) {
	doc := &ast.Document{Cases: []ast.Case{{Name: "a"}}}
	if got := knownCases(doc, nil); !reflect.DeepEqual(got, map[string]bool{"a": true}) {
		t.Fatalf("single document: %v", got)
	}
	got := knownCases(doc, map[string]bool{"b": true})
	if !reflect.DeepEqual(got, map[string]bool{"a": true, "b": true}) {
		t.Fatalf("package: %v", got)
	}
}
