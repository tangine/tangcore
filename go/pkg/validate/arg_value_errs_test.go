//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestArgValueErrs — empty ctx key, stray second-level key, scalars, allowed and too-deep containers of one value
package validate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestArgValueErrs checks argValueErrs on single values: scalars pass, a ctx
// reference needs a key, a second-level key off a ctx reference is rejected, an
// allowed container has its entries checked, and a container too deep is
// rejected once (its contents are not visited).
func TestArgValueErrs(t *testing.T) {
	s := argSite{Path: "d.md", At: ast.Span{Line: 3}, Owner: `rule "r"`, What: "rule argument"}
	cases := []struct {
		name   string
		parent ast.DoArgKind
		depth  int
		a      ast.DoArg
		want   string
	}{
		{"ctx", ast.ObjectArg, 2, ast.DoArg{Kind: ast.CtxArg, Value: "k", Sub: "s"}, ""},
		{"string", ast.ObjectArg, 3, ast.DoArg{Kind: ast.StringArg, Value: "v"}, ""},
		{"empty ctx", ast.ObjectArg, 2, ast.DoArg{Kind: ast.CtxArg}, `d.md:3: rule "r": rule argument "x" has an empty ctx key`},
		{"sub off ctx", ast.ObjectArg, 2, ast.DoArg{Kind: ast.NumberArg, Value: "1", Sub: "s"}, `rule argument "x" has a second-level key but is not a ctx reference`},
		{"object ok", ast.ObjectArg, 2, ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "y", Kind: ast.CtxArg}}}, `rule argument "x.y" has an empty ctx key`},
		{"array object ok", ast.ArrayArg, 3, ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "y", Kind: ast.NumberArg, Value: "1"}}}, ""},
		{"too deep", ast.ObjectArg, 3, ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "y", Kind: ast.CtxArg}}}, `rule argument "x" nests an object too deeply`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := argValueErrs(s, "x", c.parent, c.depth, c.a)
			got := fmt.Sprint(errs)
			if c.want == "" && len(errs) != 0 || c.want != "" && (len(errs) != 1 || !strings.Contains(got, c.want)) {
				t.Fatalf("got %s, want %q", got, c.want)
			}
		})
	}
}
