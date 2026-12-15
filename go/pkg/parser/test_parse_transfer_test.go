//ff:func feature=tango type=parser control=sequence
//ff:what TestParseTransfer — parses the spec's bank transfer example and checks key fields
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseTransfer parses the spec's "계좌 이체" (compensation) example
// verbatim and checks section counts plus the provides-body do statements and once flags it exercises.
func TestParseTransfer(t *testing.T) {
	doc, err := Parse("testdata/transfer.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Subject != "transfer" {
		t.Errorf("Subject = %q, want transfer", doc.Subject)
	}
	if len(doc.Cases) != 2 {
		t.Fatalf("len(Cases) = %d, want 2", len(doc.Cases))
	}

	withdraw := doc.Cases[0]
	if withdraw.Name != "can withdraw" {
		t.Errorf("Cases[0].Name = %q, want 'can withdraw'", withdraw.Name)
	}
	if len(withdraw.Requires) != 2 {
		t.Fatalf("withdraw.Requires = %+v, want 2 entries", withdraw.Requires)
	}
	if len(withdraw.Execs) != 0 {
		t.Fatalf("withdraw.Execs = %+v, want none (a case only judges)", withdraw.Execs)
	}
	if deposit := doc.Cases[1]; deposit.Name != "can deposit" || len(deposit.Execs) != 0 {
		t.Fatalf("Cases[1] = %+v, want 'can deposit' with no execs", deposit)
	}

	if len(doc.Provides) != 1 {
		t.Fatalf("len(Provides) = %d, want 1", len(doc.Provides))
	}
	ep := doc.Provides[0]
	if ep.Name != "transfer" || len(ep.Requires) != 3 || len(ep.Runs) != 0 {
		t.Errorf("Provides[0] = %+v", ep)
	}
	execs := ep.Execs
	if len(execs) != 3 {
		t.Fatalf("Provides[0].Execs = %+v, want 3 entries", execs)
	}
	w := execs[0]
	if w.Kind != ast.DoExec || !w.Once || w.Func == nil || w.Func.Alias != "bank" || w.Func.Name != "withdraw" || w.Node != "can withdraw" {
		t.Errorf("Execs[0] = %+v, want DoExec once bank.withdraw when 'can withdraw'", w)
	}
	if !execs[1].Once || execs[2].Once || execs[1].Node != "can deposit" || execs[2].Node != "can deposit" {
		t.Errorf("deposit execs = %+v / %+v, want [once, not-once] when 'can deposit'", execs[1], execs[2])
	}
}
