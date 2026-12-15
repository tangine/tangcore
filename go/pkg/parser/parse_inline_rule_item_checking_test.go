//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseInlineRuleItemChecking — a checking clause, with or without 'uses', is an ownership error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseInlineRuleItemChecking covers parseInlineRuleItem's checking-case
// branch.
func TestParseInlineRuleItemChecking(t *testing.T) {
	for _, in := range []string{"`n` checking `C`", "`n` uses checking `C`"} {
		_, err := parseInlineRuleItem(item{Text: in, Line: 1}, "t.md")
		var le *lineError
		if !errors.As(err, &le) || le.Code != diag.CodeOwnership {
			t.Errorf("parseInlineRuleItem(%q) = %v, want %s", in, err, diag.CodeOwnership)
		}
	}
}
