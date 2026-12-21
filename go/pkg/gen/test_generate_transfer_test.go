//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGenerateTransfer — the bank transfer example's endpoint judges each case once at its first reference and guards its once dos
package gen

import (
	"go/format"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestGenerateTransfer checks the spec's "계좌 이체" example: the transfer
// endpoint is a do func whose required checks come first, `can withdraw` and
// `can deposit` are each judged once (the second `can deposit` do reuses the
// verdict), the once dos carry the endpoint-owned keys #0 and #1, and no
// compensation call is emitted (undo has no grammar).
func TestGenerateTransfer(t *testing.T) {
	doc, err := parser.Parse("../parser/testdata/transfer.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := format.Source([]byte(src)); err != nil {
		t.Fatalf("re-format.Source: %v", err)
	}
	for _, want := range []string{
		"package testdata",
		"func Transfer(ctx tangine.Context, backing tangine.Backing) error {",
		`tangdown.Required(ctx, "from account")`,
		`"once:transfer.transfer#0"`,
		`"once:transfer.transfer#1"`,
		"bank.Withdraw(ctx, nil)",
		"if canDepositVerdict > 0 {\n\t\tif err := log.TransferComplete(ctx, nil); err != nil {",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q; got:\n%s", want, src)
		}
	}
	for c, n := range map[string]int{"canWithdrawGraph, ctx)": 1, "canDepositGraph, ctx)": 1} {
		if got := strings.Count(src, "tangdownCaseVerdict("+c); got != n+1 {
			t.Errorf("%s judged %d times (incl. the Checking rule func), want %d", c, got, n+1)
		}
	}
	if strings.Contains(src, "Compensat") {
		t.Errorf("unexpected compensation call; got:\n%s", src)
	}
}
