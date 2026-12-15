//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseInternalItem — parse one "on <event>" / "every <interval>" block
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseInternalItem parses on_decl / every_decl and their nested run/check
// declarations, collecting the errors of every child.
func parseInternalItem(it item, path string) (ast.Internal, error) {
	in, err := parseInternalHead(it, path)
	if err != nil {
		return ast.Internal{}, trailOrMiss(it, err, nil, "on", "every")
	}
	if len(it.Children) == 0 {
		return ast.Internal{}, errAt(path, it.Line, diag.CodeNestedItemsNeeded, "%q needs at least one nested do statement", it.Text)
	}
	var errs []error
	for _, child := range it.Children {
		errs = appendError(errs, requireOrderedBody(child, "internal", path))
		errs = appendError(errs, trailOrMiss(child, applyInternalChild(&in, child, path), func(x item) error {
			return applyInternalChild(&ast.Internal{}, x, path)
		}, bodyKeywords...))
		errs = appendError(errs, rejectChildren(child, path))
	}
	return in, joinErrors(errs)
}
