//ff:func feature=tango type=analyzer control=sequence
//ff:what TestClosureTransfer — the transfer example's endpoint do statements, in source order
package effects

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestClosureTransfer checks Closure on the bank transfer example: the
// summary is the `transfer` body's do statements in source order, each with
// its condition case:
//
//	do bank.withdraw          once when `can withdraw`
//	do bank.deposit           once when `can deposit`
//	do log.TransferComplete        when `can deposit`
func TestClosureTransfer(t *testing.T) {
	doc, err := parser.Parse("../parser/testdata/transfer.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	entries, err := Closure(doc, "transfer")
	if err != nil {
		t.Fatalf("Closure: %v", err)
	}
	owner := `provides "transfer"`
	want := []Entry{
		{Owner: owner, Func: ast.Ref{Alias: "bank", Name: "withdraw"}, Once: true, Case: "can withdraw"},
		{Owner: owner, Func: ast.Ref{Alias: "bank", Name: "deposit"}, Once: true, Case: "can deposit"},
		{Owner: owner, Func: ast.Ref{Alias: "log", Name: "TransferComplete"}, Case: "can deposit"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("Closure(transfer) =\n%+v\nwant\n%+v", entries, want)
	}
}
