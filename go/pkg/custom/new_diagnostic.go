//ff:func feature=custom type=util control=sequence
//ff:what newDiagnostic — 위치·코드·메시지로 진단 하나를 만들고 코드 글자에서 수준(check)·단계(P→parse, V→validate)를 채운다
package custom

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// newDiagnostic builds the diagnostic every rule of the package reports.
// Level follows the kind letter of code (diagnostic.CodeLevel); Phase is
// validate for TSV codes and parse for TSP codes.
func newDiagnostic(pos diagnostic.Pos, code, message string) diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(code)
	phase := diagnostic.PhaseParse
	if strings.Index(code, "V-") == 2 {
		phase = diagnostic.PhaseValidate
	}
	return diagnostic.Diagnostic{Pos: pos, Phase: phase, Level: level, Code: code, Message: message}
}
