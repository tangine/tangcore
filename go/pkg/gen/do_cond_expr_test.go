//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestDoCondExpr — unconditional, when, unless and gated when conditions on a verdict variable
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDoCondExpr(t *testing.T) {
	cases := []struct {
		v    string
		e    ast.Exec
		want string
	}{
		{"", ast.Exec{}, ""},
		{"cV", ast.Exec{Node: "c"}, "cV > 0"},
		{"cV", ast.Exec{Node: "c", Unless: true}, "cV <= 0"},
		{"cV", ast.Exec{Node: "c", Certainty: &ast.Certainty{Op: "at least", Percent: 75}}, "cV > 0 && cV >= 0.5"},
	}
	for _, c := range cases {
		if got := doCondExpr(c.v, c.e); got != c.want {
			t.Errorf("doCondExpr(%q, %+v) = %q, want %q", c.v, c.e, got, c.want)
		}
	}
}
