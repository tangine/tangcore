//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseWithTerm — a backtick term, a {…} block, and the second-block/empty/malformed/neither errors
package parser

import (
	"reflect"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseWithTerm checks each branch of parseWithTerm.
func TestParseWithTerm(t *testing.T) {
	if name, args, rest, err := parseWithTerm(" `t` and", false, "t.md", textAt{line: 1}); err != nil || name != "t" || args != nil || rest != " and" {
		t.Errorf("term = %q, %+v, %q, %v", name, args, rest, err)
	}
	want := []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}
	if name, args, rest, err := parseWithTerm(" {n: 1} x", false, "t.md", textAt{line: 1}); err != nil || name != "" || !reflect.DeepEqual(args, want) || rest != " x" {
		t.Errorf("block = %q, %+v, %q, %v", name, args, rest, err)
	}
	errs := []struct {
		in      string
		hasArgs bool
		msg     string
	}{
		{"{n: 1}", true, "at most one {…} argument block"},
		{"{}", false, "empty argument block {}"},
		{"{n 1}", false, "expected ':'"},
		{"n", false, "expected backtick-quoted term or {…} arguments"},
	}
	for _, c := range errs {
		if _, _, _, err := parseWithTerm(c.in, c.hasArgs, "t.md", textAt{line: 1}); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%q: err = %v, want %q", c.in, err, c.msg)
		}
	}
}
