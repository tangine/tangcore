//ff:func feature=tangdown type=parser control=sequence
//ff:what parseSubjectItems — read the document and package names from the Subject section's single item
package parser

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/expression"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// parseSubjectItems checks that the Subject section holds exactly one item
// without nested items and reads "this document is `<document>` of `<package>`"
// from it (parseSubjectItem; trailOrMiss settles a statement error), returning a Document holding only the document name (Subject), the
// package name and their spans, and the span of the subject statement. The removed
// single-name form "this document is `<x>`" is TGP-020 pointing at the new form.
func parseSubjectItems(items []item, sec section, path string) (ast.Document, error) {
	if len(items) == 0 {
		return ast.Document{}, errAt(path, sec.HeaderLine, diag.CodeRequiredSection, "tangdown:Subject requires 'this document is `name` of `package`'")
	}
	over, _ := expression.CountExceeds(nil, tangine.Backing{
		tangine.InSpec{Name: "value", Value: items},
		tangine.InSpec{Name: "max", Value: int64(1)},
	})
	if over > 0 {
		return ast.Document{}, errAt(path, items[1].Line, diag.CodeRequiredSection, "tangdown:Subject takes exactly one item ('this document is `name` of `package`'), found another: %q", items[1].Text)
	}
	it := items[0]
	if err := rejectChildren(it, path); err != nil {
		return ast.Document{}, err
	}
	d, err := parseSubjectItem(it, path)
	return d, trailOrMiss(it, err, func(c item) error {
		_, err := parseSubjectItem(c, path)
		return err
	}, "is")
}
