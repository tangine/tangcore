//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoWith — absent clause, one and several arguments, duplicates passed through, and the brace/comma/argument errors
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoWith checks that parseDoWith leaves text without "with" untouched,
// reads one or several named arguments, keeps a duplicate name for validate,
// and rejects a missing '{', an empty block, a missing ',' or '}', and a bad
// argument.
func TestParseDoWith(t *testing.T) {
	one := ast.DoArg{Name: "n", Kind: ast.NumberArg, Value: "1"}
	ok := []struct {
		in   string
		args []ast.DoArg
		rest string
	}{
		{" when `X`", nil, " when `X`"},
		{" with {n: 1} when", []ast.DoArg{one}, " when"},
		{" with { n : 1 , n: 1 }into", []ast.DoArg{one, one}, "into"},
	}
	for _, c := range ok {
		args, rest, err := parseDoWith(c.in, textAt{line: 1}, "t.md")
		if err != nil || !reflect.DeepEqual(args, c.args) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, args, rest, err)
		}
	}
	for _, in := range []string{" with n: 1", " with {}", " with {n: 1 m: 2}", " with {n: 1,}", " with {n: 1", " with {n: tru}"} {
		if _, _, err := parseDoWith(in, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
