//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseInlineRuleItem — tests parseInlineRuleItem for name, removed when form, missing uses, using-clause and host branches
package parser

import (
	"errors"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestParseInlineRuleItem(t *testing.T) {
	t.Run("NoBacktickName", func(t *testing.T) {
		_, err := parseInlineRuleItem(item{Text: "rule1 uses `f`", Line: 1}, "test.md")
		if err == nil || !strings.Contains(err.Error(), "expected backtick-quoted rule name") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("RemovedWhenForm", func(t *testing.T) {
		_, err := parseInlineRuleItem(item{Text: "`rule1` when `x` equals 1", Line: 2}, "test.md")
		var le *lineError
		if !errors.As(err, &le) || le.Code != diag.CodeRemovedForm || le.Line != 2 {
			t.Fatalf("expected TGP-020 at line 2, got %v", err)
		}
	})
	t.Run("NoUses", func(t *testing.T) {
		_, err := parseInlineRuleItem(item{Text: "`rule1` if `x` equals 1", Line: 3}, "test.md")
		if err == nil || !strings.Contains(err.Error(), "expected 'uses' after rule name") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("UsingClauseError", func(t *testing.T) {
		if _, err := parseInlineRuleItem(item{Text: "`r` uses", Line: 4}, "test.md"); err == nil {
			t.Fatal("expected a using-clause error")
		}
	})
	t.Run("Qualified", func(t *testing.T) {
		_, err := parseInlineRuleItem(item{Text: "`r` uses `f` qualified 0.5", Line: 5}, "test.md")
		var le *lineError
		if !errors.As(err, &le) || le.Code != diag.CodeOwnership {
			t.Fatalf("expected TGP-024, got %v", err)
		}
	})
	t.Run("Success", func(t *testing.T) {
		rule, err := parseInlineRuleItem(item{Text: "`r` uses `expression`.`IsNotEmpty` with {value: ctx[\"users\"]}", Line: 6}, "test.md")
		if err != nil || rule.Name != "r" || rule.Using == nil || rule.Using.Alias != "expression" || len(rule.Args) != 1 {
			t.Fatalf("unexpected rule %+v, %v", rule, err)
		}
	})
	t.Run("HostRuleWithChildren", func(t *testing.T) {
		it := item{Text: "`r` uses `f`", Line: 4, Children: []item{{Text: "and `y` is empty", Line: 5}}}
		if _, err := parseInlineRuleItem(it, "test.md"); err == nil || errorLine(err) != 5 {
			t.Fatalf("expected a nested-item error at line 5, got %v", err)
		}
	})
}
