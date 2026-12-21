//ff:func feature=tangdown type=validator control=sequence
//ff:what listOrFileDefinition — exception: a string-list or file definition always produces a Spec
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// listOrFileDefinition is an exception of termSpecGraph: a JSON string list
// and a file-backed list always materialize to a Spec.
func listOrFileDefinition(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	k := v.(ast.Definition).Kind
	if k == ast.StringListDef || k == ast.FileSpecDef {
		return 1, nil
	}
	return -1, nil
}
