//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestSortErrsByLine — violations come out in line order, ties keep their check order
package validate

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestSortErrsByLine(t *testing.T) {
	errs := []error{
		errAt("a.md", ast.Span{Line: 10}, "TGV-000", "ten"),
		errAt("a.md", ast.Span{Line: 7}, "TGV-000", "seven-first"),
		errors.New("no line"),
		errAt("a.md", ast.Span{Line: 7}, "TGV-000", "seven-second"),
	}
	got := sortErrsByLine("a.md", errs)
	want := []string{"no line", "a.md:7: seven-first", "a.md:7: seven-second", "a.md:10: ten"}
	for i, w := range want {
		if got[i].Error() != w {
			t.Errorf("position %d = %q, want %q", i, got[i].Error(), w)
		}
	}
}
