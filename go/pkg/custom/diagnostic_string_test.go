//ff:func feature=custom type=test control=iteration dimension=1
//ff:what Diagnostic.String·Sort — "file:line:col: CODE [level]: message" 꼴, 위치·코드 순 안정 정렬
package custom

import (
	"slices"
	"testing"
)

func TestDiagnosticStringSort(t *testing.T) {
	d := Diagnostic{Pos: Pos{File: "a/b.go", Line: 3, Col: 2}, Level: LevelCheck, Code: CodeIO, Message: "m"}
	if got := d.String(); got != "a/b.go:3:2: TSV-011 [check]: m" {
		t.Errorf("String = %q", got)
	}
	diags := []Diagnostic{
		{Pos: Pos{File: "b", Line: 1}, Code: CodeRead, Message: "1"},
		{Pos: Pos{File: "a", Line: 2, Col: 1}, Code: CodeSyntax, Message: "2"},
		{Pos: Pos{File: "a", Line: 2, Col: 1}, Code: CodeRead, Message: "3"},
		{Pos: Pos{File: "a", Line: 2, Col: 1}, Code: CodeRead, Message: "4"},
		{Pos: Pos{File: "a", Line: 1, Col: 9}, Code: CodeIO, Message: "5"},
	}
	Sort(diags)
	var order []string
	for _, d := range diags {
		order = append(order, d.Message)
	}
	if !slices.Equal(order, []string{"5", "3", "4", "2", "1"}) {
		t.Errorf("Sort order %v", order)
	}
}
