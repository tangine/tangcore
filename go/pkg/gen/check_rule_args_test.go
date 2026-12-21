//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCheckRuleArgs — literals and ctx refs at any depth pass; oversized and infinite numbers are rejected
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckRuleArgs(t *testing.T) {
	ok := []ast.DoArg{
		{Name: "hash", Kind: ast.CtxArg, Value: "user", Sub: "password-hash"},
		{Name: "limit", Kind: ast.NumberArg, Value: "3"},
		{Name: "opts", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "tags", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "a"}}}}},
		{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}},
	}
	if err := checkRuleArgs(`rule "r"`, 1, ok); err != nil {
		t.Fatalf("valid args rejected: %v", err)
	}
	big := ast.DoArg{Name: "opts", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "99999999999999999999"}}}
	err := checkRuleArgs(`rule "r"`, 4, append(ok, big))
	if want := `gen: rule "r" line 4: rule argument "opts": number 99999999999999999999 does not fit int64`; err == nil || err.Error() != want {
		t.Errorf("oversized: got %v, want %s", err, want)
	}
	inf := ast.DoArg{Name: "rate", Kind: ast.NumberArg, Value: "-1e400"}
	err = checkRuleArgs(`case "c" node "n"`, 5, append(ok, inf))
	if want := `gen: case "c" node "n" line 5: rule argument "rate": number -1e400 is not a finite float64`; err == nil || err.Error() != want {
		t.Errorf("infinite: got %v, want %s", err, want)
	}
}
