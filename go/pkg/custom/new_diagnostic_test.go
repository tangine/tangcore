//ff:func feature=custom type=test control=sequence
//ff:what newDiagnostic — TSP는 parse·check, TSV는 validate·check로 채운다
package custom

import (
	"testing"
)

func TestNewDiagnostic(t *testing.T) {
	at := Pos{File: "a.go", Line: 1, Col: 2}
	p := newDiagnostic(at, CodeSyntax, "m")
	v := newDiagnostic(at, CodeDuplicate, "m")
	if p.Phase != PhaseParse || p.Level != LevelCheck || p.Pos != at || p.Message != "m" || p.Code != CodeSyntax {
		t.Errorf("P = %+v", p)
	}
	if v.Phase != PhaseValidate || v.Level != LevelCheck {
		t.Errorf("V = %+v", v)
	}
}
