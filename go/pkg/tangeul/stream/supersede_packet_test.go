//ff:func feature=tangdown type=util control=sequence
//ff:what TestSupersedePacket — both endpoints resolve, or either missing one errors with case context
package stream

import (
	"strings"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestSupersedePacket resolves an edge and checks the two undeclared-node errors
// name the case.
func TestSupersedePacket(t *testing.T) {
	e := testEnc(&tidTable{nodeByCase: map[string]tangine.TID{nodeKey(0, "a"): 7, nodeKey(0, "b"): 8}})
	span := tangine.Span{Off: 1, Len: 2}
	p, err := supersedePacket(e, 0, "c", ast.Supersede{Superseder: "a", Superseded: "b"}, span)
	if err != nil || p.Prop != tangine.PropSupersedes || p.Src != 7 || p.DstTID != 8 || p.Span != span {
		t.Fatalf("supersedePacket = %+v, %v", p, err)
	}
	if _, err := supersedePacket(e, 0, "c", ast.Supersede{Superseder: "x", Superseded: "b"}, span); err == nil || !strings.Contains(err.Error(), `case "c"`) {
		t.Errorf("undeclared superseder: err = %v", err)
	}
	if _, err := supersedePacket(e, 0, "c", ast.Supersede{Superseder: "a", Superseded: "y"}, span); err == nil || !strings.Contains(err.Error(), `"y"`) {
		t.Errorf("undeclared superseded: err = %v", err)
	}
}
