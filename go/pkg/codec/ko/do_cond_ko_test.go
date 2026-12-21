//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestDoCondKo — doCondKo renders "" for an unconditional do (a gate/unless without a name is an error), the name with a 받침-selected 면/이면, 이/가 아니면 for unless (a gate with unless is an error), or the 확신 gate (propagating its error)
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDoCondKo checks the doCondKo branches: an empty Node renders "" and
// rejects Unless or a certainty gate; Unless renders the 받침-selected
// 이/가 아니면 and rejects a certainty gate; e.Certainty == nil returns the
// 받침-selected bare 면/이면 for e.Node (covering both allomorphs), and a non-nil
// Certainty delegates to renderCertaintyKo, including its error path for an unknown
// operator.
func TestDoCondKo(t *testing.T) {
	cases := []struct {
		name    string
		e       ast.Exec
		want    string
		wantErr bool
	}{
		{"Unconditional", ast.Exec{Func: &ast.Ref{Name: "f"}}, "", false},
		{"UnconditionalUnless", ast.Exec{Func: &ast.Ref{Name: "f"}, Unless: true}, "", true},
		{"UnconditionalGate", ast.Exec{Func: &ast.Ref{Name: "f"}, Certainty: &ast.Certainty{Op: "at least", Percent: 80}}, "", true},
		{"NoGateBatchim", ast.Exec{Node: "팔"}, "`팔` 이면", false},
		{"NoGateOpen", ast.Exec{Node: "휴가"}, "`휴가` 면", false},
		{"AliasCase", ast.Exec{Node: "관리 가능", NodeAlias: "adm"}, "`adm`.`관리 가능` 이면", false},
		{"GateOk", ast.Exec{Node: "팔", Certainty: &ast.Certainty{Op: "at least", Percent: 80}}, "`팔` 확신 80% 이상이면", false},
		{"UnlessBatchim", ast.Exec{Node: "응시 가능", Unless: true}, "`응시 가능` 이 아니면", false},
		{"UnlessOpen", ast.Exec{Node: "휴가", Unless: true}, "`휴가` 가 아니면", false},
		{"UnlessGate", ast.Exec{Node: "휴가", Unless: true, Certainty: &ast.Certainty{Op: "at least", Percent: 80}}, "", true},
		{"GateErr", ast.Exec{Node: "팔", Certainty: &ast.Certainty{Op: "bogus", Percent: 1}}, "", true},
	}
	for _, c := range cases {
		got, err := doCondKo(c.e)
		gotErr := err != nil
		if gotErr != c.wantErr {
			t.Errorf("%s: doCondKo(%+v) err = %v, wantErr %v", c.name, c.e, err, c.wantErr)
			continue
		}
		if c.wantErr {
			continue
		}
		if got != c.want {
			t.Errorf("%s: doCondKo(%+v) = %q, want %q", c.name, c.e, got, c.want)
		}
	}
}
