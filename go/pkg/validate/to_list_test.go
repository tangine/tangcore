//ff:func feature=tango type=util control=sequence
//ff:what TestToList — collected violations become a diag.List in order; none gives an empty list
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestToList(t *testing.T) {
	if l := toList(nil); len(l) != 0 {
		t.Fatalf("toList(nil) = %v", l)
	}
	l := toList([]error{errAt("a.md", ast.Span{Line: 2}, diag.CodeCycle, "x"), errAt("a.md", ast.Span{Line: 1}, diag.CodeEdgeNode, "y")})
	if len(l) != 2 || l[0].Code != diag.CodeCycle || l[1].Pos.Line != 1 {
		t.Fatalf("toList = %#v", l)
	}
}
