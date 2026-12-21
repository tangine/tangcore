//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseCertaintyClauseFraction — a fractional certainty percent is a number error
package parser

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// TestParseCertaintyClauseFraction covers parseCertaintyClause's
// non-integer percent branch.
func TestParseCertaintyClauseFraction(t *testing.T) {
	_, err := parseCertaintyClause("if at least 7.5% certain", "t.md", 1)
	var le *lineError
	if !errors.As(err, &le) || le.Code != diag.CodeNumber {
		t.Errorf("err = %v, want %s", err, diag.CodeNumber)
	}
}
