//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestClosureUnknownCaseAtTop — an endpoint's legacy Runs naming an absent case is not followed, so it is no error
package effects

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestClosureUnknownCaseAtTop checks that an endpoint whose legacy Runs list
// names a case absent from doc.Cases is no longer an effects error: Closure
// does not follow Runs (Validate rejects the legacy field).
func TestClosureUnknownCaseAtTop(t *testing.T) {
	doc := &ast.Document{
		Provides: []ast.Endpoint{{Name: "start", Runs: []string{"missing"}}},
	}
	entries, err := Closure(doc, "start")
	if err != nil || len(entries) != 0 {
		t.Fatalf("Closure(start) = %+v, %v; want empty, nil", entries, err)
	}
}
