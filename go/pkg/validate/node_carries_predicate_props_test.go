//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestNodeCarriesPredicateProps — nodeCarriesPredicateProps holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestNodeCarriesPredicateProps(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{bindingFact{Node: ast.Node{Grounds: []string{"g"}}}, 1}, {bindingFact{Node: ast.Node{Name: "n"}}, -1}} {
		ctx := tangine.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := nodeCarriesPredicateProps(ctx, nil); got != c.want {
			t.Errorf("nodeCarriesPredicateProps(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
