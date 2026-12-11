//ff:func feature=tango type=validator control=sequence
//ff:what listOrFileDefinition — exception: a string-list or file definition always produces a Spec
package validate

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tango/go/pkg/ast"
)

// listOrFileDefinition is an exception of termSpecGraph: a JSON string list
// and a file-backed list always materialize to a Spec.
func listOrFileDefinition(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
	v, _ := ctx.Get("fact")
	k := v.(ast.Definition).Kind
	if k == ast.StringListDef || k == ast.FileSpecDef {
		return 1, nil
	}
	return -1, nil
}
