//ff:func feature=custom type=test control=sequence
//ff:what sortDiagnostics — 파일·줄·열·코드 순, 같으면 메시지 순으로 정렬한다
package custom

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSortDiagnostics(t *testing.T) {
	at := diagnostic.Pos{File: "a.go", Line: 1}
	got := sortDiagnostics([]diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "b.go"}, Code: CodeRead},
		{Pos: at, Code: CodeSyntax, Message: "z"},
		{Pos: at, Code: CodeSyntax, Message: "a"},
	})
	if got[0].Message != "a" || got[1].Message != "z" || got[2].File != "b.go" {
		t.Errorf("sorted = %v", got)
	}
}
