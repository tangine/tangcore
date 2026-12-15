//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMatchDoKo — a do statement reads its condition, gate, once, and blocks; a miss, a bad gate, or a bad block is an error
package ko

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchDoKo(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"`F` 한다", " F once=false unless=false cert=false args=0 outs=0", ""},
		{"`C` 가 아니면 한 번만 {a: 1} 로 `p`.`F` 해서 {s: 맥락[\"s\"]} 에 쓴다", "C F once=true unless=true cert=false args=1 outs=1", ""},
		{"`C` 확신 75% 이상이면 `F` 한다", "C F once=false unless=false cert=true args=0 outs=0", ""},
		{"`adm`.`C` 면 `F` 한다", "adm.C F once=false unless=false cert=false args=0 outs=0", ""},
		{"`C` 확신 75% 아무면 `F` 한다", "", diag.CodeSyntax},
		{"{} 로 `F` 한다", "", diag.CodeArgBlock},
		{"`C` 를 `F` 한다", "", diag.CodeSyntax},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		ex, err := matchDoKo(toks, scan.Item{No: 1}, "t.md")
		got := ""
		if ex.Func != nil {
			got = fmt.Sprintf("%s%s %s once=%v unless=%v cert=%v args=%d outs=%d", map[bool]string{true: ex.NodeAlias + ".", false: ""}[ex.NodeAlias != ""], ex.Node, ex.Func.Name, ex.Once, ex.Unless, ex.Certainty != nil, len(ex.Args), len(ex.Outputs))
		}
		if got != c.want || codeOfKo(err) != c.code {
			t.Errorf("matchDoKo(%q) = %q, %v; want %q, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
