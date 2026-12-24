//ff:func feature=custom type=test control=sequence
//ff:what newDiagnostic — TSP는 parse·check, TSV는 validate·check로 채운다
package custom

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestNewDiagnostic(t *testing.T) {
	at := diagnostic.Pos{File: "a.go", Line: 1, Col: 2}
	p := newDiagnostic(at, CodeSyntax, "m")
	v := newDiagnostic(at, CodeDuplicate, "m")
	if p.Phase != diagnostic.PhaseParse || p.Level != diagnostic.LevelCheck || p.Pos != at || p.Message != "m" || p.Code != CodeSyntax {
		t.Errorf("P = %+v", p)
	}
	if v.Phase != diagnostic.PhaseValidate || v.Level != diagnostic.LevelCheck {
		t.Errorf("V = %+v", v)
	}
}
