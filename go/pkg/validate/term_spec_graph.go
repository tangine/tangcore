//ff:func feature=tango type=validator control=sequence
//ff:what termSpecGraph — TGV-014 as a toulmin graph: a with term's definition is no Spec, except a list/file or a typed value
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func termSpecGraph(f ast.Definition) bool {
	return violates(check.CheckingInvalidspec, map[string]any{"list": f.Kind == ast.StringListDef, "fileSpec": f.Kind == ast.FileSpecDef, "constant": f.Kind == ast.ConstDef, "reference": f.SpecRef != nil})
}
