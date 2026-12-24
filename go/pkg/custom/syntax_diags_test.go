//ff:func feature=custom type=test control=sequence
//ff:what syntaxDiags — ErrorList의 오류마다 TSP-002 하나(위치 그대로, 문구는 Msg, 원문은 Basis), 빈 목록은 빈 결과
package custom

import (
	"go/scanner"
	"go/token"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSyntaxDiags(t *testing.T) {
	var list scanner.ErrorList
	list.Add(token.Position{Filename: "p/a.go", Line: 2, Column: 5}, "expected ';'")
	list.Add(token.Position{Filename: "p/a.go", Line: 2, Column: 5}, "expected ';'")
	got := syntaxDiags(list)
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "p/a.go", Line: 2, Col: 5}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeSyntax, Message: "expected ';'", Basis: []string{"p/a.go:2:5: expected ';'"}}
	if len(got) != 2 || !diagnostic.Equal(got[0], want) || !diagnostic.Equal(got[1], want) {
		t.Errorf("diags = %v", got)
	}
	if got := syntaxDiags(nil); len(got) != 0 {
		t.Errorf("empty = %v", got)
	}
}
