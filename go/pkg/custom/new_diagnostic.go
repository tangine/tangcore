//ff:func feature=custom type=util control=sequence
//ff:what newDiagnostic — 위치·코드·메시지로 진단 하나를 만들고 코드 글자에서 수준(check)·단계(P→parse, V→validate)를 채운다
package custom

import (
	"strings"
)

// newDiagnostic builds the diagnostic every rule of the package reports.
// Level follows the kind letter of code (codeLevel); Phase is
// validate for TSV codes and parse for TSP codes.
func newDiagnostic(pos Pos, code, message string) Diagnostic {
	level, _ := codeLevel(code)
	phase := PhaseParse
	if strings.Index(code, "V-") == 2 {
		phase = PhaseValidate
	}
	return Diagnostic{Pos: pos, Phase: phase, Level: level, Code: code, Message: message}
}
