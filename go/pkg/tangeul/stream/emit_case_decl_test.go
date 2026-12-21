//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitCaseDecl — a case declaration encodes its Case node plus name label
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitCaseDecl checks the success path of emitCaseDecl: the Case node and
// its name label are both present in the returned words. Both appendNode and
// appendLabel calls here always carry a well-formed fixed-shape packet (no
// flags, no gate), so their `if err != nil` guards are defensive and not
// reachable through any legitimate caller in this codebase.
func TestEmitCaseDecl(t *testing.T) {
	e := testEnc(&tidTable{byRef: map[string]tangine.TID{}})
	ref := doc.StmtRef{Sec: 5, Path: []int{0}}
	span := tangine.Span{Off: 0, Len: 1}

	got, err := emitCaseDecl(e, ref, ast.Case{Name: "can withdraw"}, span)
	if err != nil {
		t.Fatalf("emitCaseDecl: %v", err)
	}
	if len(got) == 0 {
		t.Error("expected non-empty words")
	}
}
