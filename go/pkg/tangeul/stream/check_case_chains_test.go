//ff:func feature=tangdown type=util control=sequence
//ff:what TestCheckCaseChains — plain edges pass, a valid chain passes, a truncated chain fails
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestCheckCaseChains walks a case's Supersedes, checking only chain heads.
func TestCheckCaseChains(t *testing.T) {
	chain := expandChain([]string{"a", "b", "c"})
	ok := &ast.Case{Supersedes: append([]ast.Supersede{{Superseder: "x", Superseded: "y"}}, chain...)}
	if err := checkCaseChains(ok); err != nil {
		t.Fatalf("valid case: %v", err)
	}
	if err := checkCaseChains(&ast.Case{Supersedes: chain[:2]}); err == nil {
		t.Fatal("truncated chain: want error")
	}
}
