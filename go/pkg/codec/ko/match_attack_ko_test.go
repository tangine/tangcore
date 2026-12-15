//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMatchAttackKo — 무효다 and 공격한다 edges; a missing 면 or a bad force is an error
package ko

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchAttackKo(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"`Y` 이면 `X` 무효다", "Y>X", ""},
		{"`Y` 면 `X` 를 0.5의 세기로 공격한다", "Y>X 0.5", ""},
		{"`Y` 와 `X` 무효다", ">", diag.CodeSyntax},
		{"`Y` 면 `X` 를 1.5의 세기로 공격한다", "Y>X 0", diag.CodeNumber},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		a, err := matchAttackKo(toks, scan.Item{No: 1}, "t.md")
		got := a.Attacker + ">" + a.Target
		if a.Force != nil {
			got += fmt.Sprintf(" %g", *a.Force)
		}
		if got != c.want || codeOfKo(err) != c.code {
			t.Errorf("matchAttackKo(%q) = %q, %v; want %q, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
