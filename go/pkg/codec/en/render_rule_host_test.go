//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderRuleHost — a host rule renders "uses" with optional with (terms, {…} args)/grounded-on clauses, and an argument error
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRenderRuleHost(t *testing.T) {
	bare := ast.InlineRule{Name: "tries exhausted", Using: &ast.Ref{Alias: "ratchet", Name: "triesExhausted"}}
	if got, err := renderRule(bare); err != nil || got != "`tries exhausted` uses `ratchet`.`triesExhausted`" {
		t.Fatalf("bare host rule = %q, %v", got, err)
	}
	full := ast.InlineRule{
		Name:    "tries exhausted",
		Using:   &ast.Ref{Alias: "ratchet", Name: "triesExhausted"},
		With:    []string{"max attempts", "window"},
		Grounds: []string{"attempts", "log"},
	}
	want := "`tries exhausted` uses `ratchet`.`triesExhausted` with `max attempts` and `window` grounded on `attempts` and `log`"
	if got, err := renderRule(full); err != nil || got != want {
		t.Fatalf("full host rule = %q, %v, want %q", got, err, want)
	}
	full.Args = []ast.DoArg{{Name: "limit", Kind: ast.NumberArg, Value: "5"}}
	want = "`tries exhausted` uses `ratchet`.`triesExhausted` with `max attempts` and `window` and {limit: 5} grounded on `attempts` and `log`"
	if got, err := renderRule(full); err != nil || got != want {
		t.Fatalf("host rule with args = %q, %v, want %q", got, err, want)
	}
	full.Args[0].Kind = "bool"
	if _, err := renderRule(full); err == nil {
		t.Fatal("host rule with an unrenderable argument: expected error")
	}
}
