//ff:func feature=tangdown type=validator control=sequence
//ff:what validateSource — test helper: parses src as iv.md and returns Validate's error
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// validateSource parses src as "iv.md" (failing the test on a parse error)
// and returns Validate's result.
func validateSource(t *testing.T, src string) error {
	t.Helper()
	doc, err := parser.ParseSource(src, "iv.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	return Validate(doc)
}
