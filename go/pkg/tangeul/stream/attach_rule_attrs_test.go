//ff:func feature=tangdown type=util control=sequence
//ff:what TestAttachRuleAttrs — host function, with and grounds set their flags and lists; each issue failure propagates
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestAttachRuleAttrs(t *testing.T) {
	var pre, body []core.Word
	var p tangine.NodePacket
	if err := attachRuleAttrs(testEnc(nil), &pre, &body, &ast.Ref{Name: "f"}, []string{"w"}, []string{"g1", "g2"}, tangine.Span{}, &p); err != nil {
		t.Fatal(err)
	}
	want := tangine.NodeFlagFunc | tangine.NodeFlagWith | tangine.NodeFlagGrounds
	if p.Flags != want || p.Func == nil || len(p.With) != 1 || len(p.Grounds) != 2 {
		t.Fatalf("got %+v", p)
	}
	var none tangine.NodePacket
	if err := attachRuleAttrs(testEnc(nil), &pre, &body, nil, nil, nil, tangine.Span{}, &none); err != nil || none.Flags != 0 {
		t.Fatalf("no attrs: %+v %v", none, err)
	}
	var q tangine.NodePacket
	if err := attachRuleAttrs(testEnc(&tidTable{}), &pre, &body, &ast.Ref{Alias: "missing", Name: "f"}, nil, nil, tangine.Span{}, &q); err == nil {
		t.Fatal("undeclared alias: want error")
	}
}
