//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseCaseItem — parse one "in case of `name`" block with its body
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// parseCaseItem parses the "in case of `<name>`" head (parseCaseHead, its
// error settled by trailOrMiss) and dispatches its children to requires, node
// registrations, attack edges, or exec edges, preserving the document
// declaration order of exec edges (§실행 순서 결정론). Errors in the children
// are collected, so every bad child is reported; a child's statement error is
// settled by trailOrMiss against the case-body forms.
func parseCaseItem(it item, path string) (ast.Case, error) {
	c, err := parseCaseHead(it, path)
	if err != nil {
		return ast.Case{}, trailOrMiss(it, err, func(x item) error {
			_, err := parseCaseHead(x, path)
			return err
		}, "case", "define")
	}
	if _, required := takeKeyword(it.Text, "define the case of"); required {
		return c, rejectChildren(it, path)
	}
	var errs []error
	started := false
	for _, child := range it.Children {
		if !child.Ordered {
			sk, err := caseProperty(&c, child.Text, child.Line, child.Col, path, started)
			if sk == 0 && err == nil {
				err = requireOrderedBody(child, "case", path)
			}
			errs = appendError(errs, err)
			errs = appendError(errs, rejectChildren(child, path))
			continue
		}
		started = true
		before := len(c.Attacks)
		errs = appendError(errs, trailOrMiss(child, applyCaseChild(&c, child, path), func(x item) error {
			return applyCaseChild(&ast.Case{}, x, path)
		}, caseBodyKeywords...))
		if len(c.Attacks) > before {
			errs = appendError(errs, parseTickRates(&c.Attacks[before], child, path))
			continue
		}
		errs = appendError(errs, rejectChildren(child, path))
	}
	return c, joinErrors(errs)
}
