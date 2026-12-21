//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestErrLine — line extraction from "path:line: message" violations, with 0 for anything else
package validate

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestErrLine(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{errAt("a.md", ast.Span{Line: 12}, "TGV-000", "x"), 12},
		{errors.New("b.md:3: other file"), 0},
		{errors.New("a.md:x: not a number"), 0},
		{errors.New("a.md:7"), 0},
		{errAt("b.md", ast.Span{Line: 4}, "TGV-000", "other path"), 0},
	}
	for _, c := range cases {
		if got := errLine("a.md", c.err); got != c.want {
			t.Errorf("errLine(%q) = %d, want %d", c.err, got, c.want)
		}
	}
}
