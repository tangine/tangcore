//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRenderWithKo — renderWithKo covers empty, single, multi 그리고 chains, 받침 을/를 selection, the {…} rule argument block, and its error
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderWithKo checks the empty list (empty string), a single-term modifier,
// a multi-term 그리고 chain, the 받침-driven object particle on the last term
// (록 받침 → 을, ASCII → 를, 력 받침 → 을), a block alone and after the terms
// (canonical order: terms first, then the block, then 을), and an unrenderable
// argument.
func TestRenderWithKo(t *testing.T) {
	n := []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "3"}}
	cases := []struct {
		with []string
		args []ast.DoArg
		want string
	}{
		{nil, nil, ""},
		{[]string{"차단 목록"}, nil, "`차단 목록` 을 기준으로 하는"},
		{[]string{"a", "b", "c"}, nil, "`a` 그리고 `b` 그리고 `c` 를 기준으로 하는"},
		{[]string{"신용 기준", "연체 이력"}, nil, "`신용 기준` 그리고 `연체 이력` 을 기준으로 하는"},
		{nil, n, "{n: 3} 을 기준으로 하는"},
		{[]string{"a"}, n, "`a` 그리고 {n: 3} 을 기준으로 하는"},
	}
	for _, c := range cases {
		if got, err := renderWithKo(c.with, c.args); err != nil || got != c.want {
			t.Errorf("renderWithKo(%v, %v) = %q, %v; want %q", c.with, c.args, got, err, c.want)
		}
	}
	if _, err := renderWithKo(nil, []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "x"}}); err == nil {
		t.Error("unrenderable argument: expected error")
	}
}
