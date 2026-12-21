//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeWithTermKo — a backtick term, a {…} block, the alias-half/none backtracks, and the block errors
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestTakeWithTermKo checks each takeWithTermKo outcome: a backtick term, a
// {…} block (args, empty term), a backtrack (ok=false, s returned) for a
// non-term and for the alias half of a ref, and errors for an empty block, a
// malformed block, and a second block.
func TestTakeWithTermKo(t *testing.T) {
	term, args, tail, ok, err := takeWithTermKo(" `차단 목록` 을", false, 1, "t.md")
	if term != "차단 목록" || args != nil || tail != " 을" || !ok || err != nil {
		t.Errorf("term: %q %v %q %v %v", term, args, tail, ok, err)
	}
	term, args, tail, ok, err = takeWithTermKo(" {a: 1}을", false, 1, "t.md")
	zeroPosKo(&args)
	if term != "" || !reflect.DeepEqual(args, []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}) || tail != "을" || !ok || err != nil {
		t.Errorf("block: %q %v %q %v %v", term, args, tail, ok, err)
	}
	for _, in := range []string{"가중치 0.8", "`a`.`f` 쓰는"} {
		if _, _, tail, ok, err := takeWithTermKo(in, false, 1, "t.md"); ok || err != nil || tail != in {
			t.Errorf("%q: want backtrack, got %q %v %v", in, tail, ok, err)
		}
	}
	for _, c := range []struct {
		in       string
		hasBlock bool
	}{{"{}", false}, {"{a 1}", false}, {"{a: 1}", true}} {
		if _, _, _, ok, err := takeWithTermKo(c.in, c.hasBlock, 1, "t.md"); ok || err == nil {
			t.Errorf("%q (hasBlock=%v): expected error", c.in, c.hasBlock)
		}
	}
}
