//ff:func feature=tango type=parser control=sequence
//ff:what TestParseUsingClause_Args — tests parseUsingClause returning the with clause's {…} rule arguments next to its terms
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseUsingClause_Args checks that a with clause holding terms and one
// {…} block returns the terms and the block's arguments, and the qualified
// clause after it still parses.
func TestParseUsingClause_Args(t *testing.T) {
	_, with, args, qual, _, rest, err := parseUsingClause("`auth`.`VerifyPassword` with `blocklist` and {password: ctx[\"request\"][\"password\"]} qualified 0.5", "test.md", textAt{line: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []ast.DoArg{{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}
	if !reflect.DeepEqual(with, []string{"blocklist"}) || !reflect.DeepEqual(args, want) || qual == nil || *qual != 0.5 || rest != "" {
		t.Errorf("got with=%v args=%+v qual=%v rest=%q", with, args, qual, rest)
	}
}
