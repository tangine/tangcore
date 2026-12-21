//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseFileDefinitionTrailing — text after the file path is a trailing-text error
package parser

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// TestParseFileDefinitionTrailing covers parseFileDefinition's trailing-text
// branch.
func TestParseFileDefinitionTrailing(t *testing.T) {
	_, matched, err := parseFileDefinition("d", " reads `JSON` from \"./d.json\" now", "t.md", 4)
	var le *lineError
	if !matched || !errors.As(err, &le) || le.Code != diag.CodeTrailingText {
		t.Errorf("parseFileDefinition = %v, %v; want %s", matched, err, diag.CodeTrailingText)
	}
}
