//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestArrayElementObject — arrayElementObject holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestArrayElementObject(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{nestingFact{Depth: 3, Parent: ast.ArrayArg, Kind: ast.ObjectArg}, 1}, {nestingFact{Depth: 3, Parent: ast.ObjectArg, Kind: ast.ObjectArg}, -1}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := arrayElementObject(ctx, nil); got != c.want {
			t.Errorf("arrayElementObject(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
