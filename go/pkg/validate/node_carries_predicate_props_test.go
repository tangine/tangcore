//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestNodeCarriesPredicateProps — nodeCarriesPredicateProps holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNodeCarriesPredicateProps(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{bindingFact{Node: ast.Node{Grounds: []string{"g"}}}, 1}, {bindingFact{Node: ast.Node{Name: "n"}}, -1}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := nodeCarriesPredicateProps(ctx, nil); got != c.want {
			t.Errorf("nodeCarriesPredicateProps(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
