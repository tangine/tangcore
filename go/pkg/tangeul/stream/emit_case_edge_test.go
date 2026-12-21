//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestEmitCaseEdge — undeclared case target is a hard error, a declared target encodes an edge
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestEmitCaseEdge covers both emitCaseEdge branches: an undeclared case name
// (not present in caseByName) is a hard error, and a declared name resolves and
// encodes the edge. appendEdge's own `if err != nil` guard is not reachable here
// since PropTriggers/PropEvaluates/PropAttacks all take the fixed-width DstTID
// slot with no gate flag, so EncodeEdge cannot fail for these fixed shapes.
func TestEmitCaseEdge(t *testing.T) {
	e := testEnc(&tidTable{caseByName: map[string]tangine.TID{"can deposit": 9}})
	span := tangine.Span{Off: 0, Len: 1}

	cases := []struct {
		name    string
		prop    tangine.PropCode
		target  string
		wantErr bool
	}{
		{"undeclared run", tangine.PropTriggers, "missing", true},
		{"undeclared check", tangine.PropEvaluates, "missing", true},
		{"declared", tangine.PropTriggers, "can deposit", false},
	}
	for _, c := range cases {
		got, err := emitCaseEdge(e, c.prop, 4, c.target, span)
		if c.wantErr && err == nil {
			t.Errorf("%s: expected error, got nil", c.name)
		}
		if c.wantErr {
			continue
		}
		if err != nil {
			t.Fatalf("%s: emitCaseEdge: %v", c.name, err)
		}
		if len(got) == 0 {
			t.Errorf("%s: expected non-empty words", c.name)
		}
	}
}
