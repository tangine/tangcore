//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMatchNodeKo — a node registration reads its name and role; a broken form or a bad clause is an error
package ko

import (
	"fmt"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchNodeKo(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"`X` 는 일반 규칙이다", "X 0", ""},
		{"`X` 는 `p`.`f` 쓰는 예외 규칙이다", "X 2", ""},
		{"`X` 는 그냥 일반 규칙이다", " 0", diag.CodeSyntax},
		{"`X` 는 {} 을 기준으로 하는 반박 규칙이다", " 1", diag.CodeArgBlock},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		n, err := matchNodeKo(toks, scan.Item{No: 1}, "t.md")
		if got := fmt.Sprintf("%s %d", n.Name, n.Role); got != c.want || codeOfKo(err) != c.code {
			t.Errorf("matchNodeKo(%q) = %q, %v; want %q, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
