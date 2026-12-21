//ff:func feature=tangdown type=parser control=sequence
//ff:what parseSubjectSection — parse the tangdown:Subject section's document and package names
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseSubjectSection parses "this document is `<document>` of `<package>`":
// exactly one item, without nested items, returning a Document holding the
// document name, the package name and their spans (parseSubjectItems). Line-level errors and the item check are reported together.
func parseSubjectSection(sec section, path string) (ast.Document, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	subject, itemErr := parseSubjectItems(items, sec, path)
	return subject, joinErrors(appendError(appendError(nil, err), itemErr))
}
