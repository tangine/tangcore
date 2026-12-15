//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestNodeFromCapsKo — a node's name, 기준 terms and arguments, 근거, 보고 level, FUNC/판정 clause, and 가중치; a bad argument block or weight is an error
package ko

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestNodeFromCapsKo(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"`X` 는 일반 규칙이다", "X [] [] 0 using=false checking=false args=0 q=false", ""},
		{"`X` 는 `a` 그리고 {k: 1} 를 기준으로 하는, `g` 를 근거로 하는, 가중치 0.8의, 실패를 보고하는 `p`.`f` 쓰는 반박 규칙이다", "X [a] [g] 1 using=true checking=false args=1 q=true", ""},
		{"`X` 는 검토 를 보고하는 `Y` 판정 쓰는 예외 규칙이다", "X [] [] 2 using=false checking=true args=0 q=false", ""},
		{"`X` 는 {} 을 기준으로 하는 일반 규칙이다", " [] [] 0 using=false checking=false args=0 q=false", diag.CodeArgBlock},
		{"`X` 는 가중치 2 의 일반 규칙이다", "X [] [] 0 using=false checking=false args=0 q=true", diag.CodeNumber},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		caps, _ := matchPatternKo(nodePatKo, toks)
		n, err := nodeFromCapsKo(caps, scan.Item{No: 1}, "t.md")
		got := fmt.Sprintf("%s %v %v %d using=%v checking=%v args=%d q=%v", n.Name, n.With, n.Grounds, n.Level, n.Using != nil, n.Checking != nil, len(n.Args), n.Qualified != nil)
		if got != c.want || codeOfKo(err) != c.code {
			t.Errorf("nodeFromCapsKo(%q) = %q, %v; want %q, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
