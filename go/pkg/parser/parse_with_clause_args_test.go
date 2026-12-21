//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseWithClause_Args — a {…} block at any position among the terms, a block alone, and the second-block/empty-block/bad-block errors
package parser

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseWithClause_Args checks that parseWithClause accepts one {…} rule
// argument block before, between or after the terms or alone (terms keep
// their order without the block), and rejects a second block, an empty block,
// and a malformed block.
func TestParseWithClause_Args(t *testing.T) {
	pw := []ast.DoArg{{Name: "pw", Kind: ast.CtxArg, Value: "req", Sub: "pw"}}
	ok := []struct {
		in    string
		terms []string
	}{
		{"{pw: ctx[\"req\"][\"pw\"]} rest", nil},
		{"{pw: ctx[\"req\"][\"pw\"]} and `a` rest", []string{"a"}},
		{"`a` and {pw: ctx[\"req\"][\"pw\"]} and `b` rest", []string{"a", "b"}},
		{"`a` and `b` and {pw: ctx[\"req\"][\"pw\"]} rest", []string{"a", "b"}},
	}
	for _, c := range ok {
		terms, args, rest, err := parseWithClause(c.in, "t.md", textAt{line: 1})
		if err != nil || !reflect.DeepEqual(terms, c.terms) || !reflect.DeepEqual(args, pw) || rest != " rest" {
			t.Errorf("%q = %v, %+v, %q, %v", c.in, terms, args, rest, err)
		}
	}
	for _, in := range []string{
		"{a: 1} and {b: 2}",
		"`a` and {}",
		"{a: 1",
		"{a: {b: }}",
	} {
		if _, _, _, err := parseWithClause(in, "t.md", textAt{line: 1}); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
