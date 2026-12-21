//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestTickFuncName — tests tickFuncName for first-do-condition seed, unconditional first do, and no do statements, after the document name
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTickFuncName(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		in      ast.Internal
		idx     int
		want    string
	}{
		{"first do condition seeds", "news", ast.Internal{Execs: []ast.Exec{{Node: "caseA"}, {Node: "caseB"}}}, 0, "tickNewsCaseA0"},
		{"unconditional first do falls back to tick", "news", ast.Internal{Execs: []ast.Exec{{}, {Node: "caseB"}}}, 1, "tickNewsTick1"},
		{"default tick seed without do statements or document name", "", ast.Internal{}, 2, "tickTick2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tickFuncName(tt.subject, tt.in, tt.idx)
			if got != tt.want {
				t.Errorf("tickFuncName() = %q, want %q", got, tt.want)
			}
		})
	}
}
