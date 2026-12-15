//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestEmitRule — encodes a Rules host rule node, and propagates attribute and rule-argument errors
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestEmitRule covers the attribute and rule-argument error paths alongside
// the success path. appendNode/appendLabel never fail here (NodeRule/PropLabel are always
// emitted with consistent flags), so their error-return lines are unreachable
// through any legitimate call and are not exercised.
func TestEmitRule(t *testing.T) {
	ref := doc.StmtRef{Sec: 4, Path: []int{0}}
	span := toulmin.Span{}

	cases := []struct {
		name    string
		rule    ast.InlineRule
		wantErr bool
	}{
		{"bare host", ast.InlineRule{Name: "ready", Using: &ast.Ref{Name: "f"}}, false},
		{"rule arguments", ast.InlineRule{Name: "args", Using: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "a", Kind: ast.StringArg, Value: "x"}}}, true},
		{"undeclared using alias", ast.InlineRule{Name: "host", Using: &ast.Ref{Alias: "missing", Name: "f"}}, true},
	}

	check := func(t *testing.T, rule ast.InlineRule, wantErr bool) {
		e := &enc{tt: &tidTable{byRef: map[string]toulmin.TID{}}, wire: testWire, next: 100}
		got, err := emitRule(e, ref, rule, span)
		if wantErr && err == nil {
			t.Fatalf("emitRule(%+v): expected error, got nil", rule)
		}
		if wantErr {
			return
		}
		if err != nil {
			t.Fatalf("emitRule(%+v): %v", rule, err)
		}
		if len(got) == 0 {
			t.Errorf("emitRule(%+v): expected non-empty words", rule)
		}
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.rule, c.wantErr) })
	}

	ruleRef := doc.StmtRef{Sec: toulmin.SectionRules, Path: []int{0}}
	host := ast.InlineRule{Name: "h", Using: &ast.Ref{Name: "f"}, Grounds: []string{"g"}}
	if ws, err := emitRule(testEnc(nodeTT(ruleRef, 1)), ruleRef, host, toulmin.Span{}); err != nil || len(ws) == 0 {
		t.Fatalf("host rule: %v", err)
	}
}
