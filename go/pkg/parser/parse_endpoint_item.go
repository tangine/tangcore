//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseEndpointItem — parse one "provides `name`" endpoint block
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseEndpointItem parses the "provides `<name>`" head (parseEndpointHead,
// its error settled by trailOrMiss) and its nested required fields and do
// statements, collecting the errors of every child.
func parseEndpointItem(it item, path string) (ast.Endpoint, error) {
	ep, err := parseEndpointHead(it, path)
	if err != nil {
		return ast.Endpoint{}, trailOrMiss(it, err, func(c item) error {
			_, err := parseEndpointHead(c, path)
			return err
		}, "provides")
	}
	if len(it.Children) == 0 {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeNestedItemsNeeded, "provides `%s` needs at least one nested item (`name` is required, or a do statement)", ep.Name)
	}
	var errs []error
	for _, child := range it.Children {
		errs = appendError(errs, requireOrderedBody(child, "provides", path))
		if m := eachEN.FindStringSubmatch(child.Text); m != nil {
			errs = appendError(errs, applyEach(&ep, child, path, m))
			continue
		}
		errs = appendError(errs, rejectChildren(child, path))
		errs = appendError(errs, trailOrMiss(child, applyEndpointChild(&ep, child, path), func(x item) error {
			return applyEndpointChild(&ast.Endpoint{}, x, path)
		}, bodyKeywords...))
	}
	return ep, joinErrors(errs)
}
