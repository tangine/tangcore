//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what syntaxDiags — go/parser의 scanner.ErrorList를 하나도 빠짐없이 TSP-002로 편다(문구는 Msg, 원문 전체는 Basis, 열은 바이트 그대로)
package custom

import (
	"go/scanner"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// syntaxDiags turns every error of list into one TSP-002, in list order
// (go/parser sorts it by position). The message is go/parser's Msg; the
// full error text (file:line:col: msg) is the Basis. go/token columns
// are bytes, the unit of diagnostic.Pos, so they are kept as they are.
func syntaxDiags(list scanner.ErrorList) []diagnostic.Diagnostic {
	out := make([]diagnostic.Diagnostic, 0, len(list))
	for _, e := range list {
		d := newDiagnostic(diagnostic.Pos{File: e.Pos.Filename, Line: e.Pos.Line, Col: e.Pos.Column}, CodeSyntax, e.Msg)
		d.Basis = []string{e.Error()}
		out = append(out, d)
	}
	return out
}
