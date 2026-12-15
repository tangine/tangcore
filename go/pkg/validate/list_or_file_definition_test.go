//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestListOrFileDefinition — listOrFileDefinition holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestListOrFileDefinition(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{ast.Definition{Kind: ast.FileSpecDef}, 1}, {ast.Definition{Kind: ast.ConstDef}, -1}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := listOrFileDefinition(ctx, nil); got != c.want {
			t.Errorf("listOrFileDefinition(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
