//ff:func feature=tango type=codegen control=sequence
//ff:what TestBuildRules — tests buildRules for empty, host rules, rule-argument and missing-host-function errors
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestBuildRules(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if err := buildRules(nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("host rules", func(t *testing.T) {
		rules := []ast.InlineRule{
			{Name: "host only", Using: &ast.Ref{Alias: "ratchet", Name: "triesExhausted"}},
			{Name: "h", Using: &ast.Ref{Name: "f"}},
		}
		if err := buildRules(rules); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("rule argument gen cannot register", func(t *testing.T) {
		rules := []ast.InlineRule{{Name: "host", Using: &ast.Ref{Alias: "a", Name: "F"}, Line: 2,
			Args: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "99999999999999999999"}}}}
		err := buildRules(rules)
		if err == nil || err.Error() != `gen: rule "host" line 2: rule argument "n": number 99999999999999999999 does not fit int64` {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("no host function", func(t *testing.T) {
		err := buildRules([]ast.InlineRule{{Name: "bad rule"}})
		if err == nil || err.Error() != `gen: rule "bad rule" has no host function` {
			t.Fatalf("err = %v", err)
		}
	})
}
