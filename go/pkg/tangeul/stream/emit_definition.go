//ff:func feature=tangdown type=util control=sequence
//ff:what emitDefinition — dispatch a Definitions statement to the term declaration or struct field
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitDefinition routes a Definitions coordinate: a two-element path is a struct
// `has` field, a one-element path is the term declaration itself.
func emitDefinition(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	if len(ref.Path) == 2 {
		return emitStructField(e, ref, elem.(ast.Field), span)
	}
	return emitTermDecl(e, ref, elem.(ast.Definition), span)
}
