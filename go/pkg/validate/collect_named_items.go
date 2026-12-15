//ff:func feature=tango type=util control=iteration dimension=1
//ff:what collectNamedItems — every name written in a document, in section order
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// collectNamedItems gathers every name a document writes — declarations
// (Subject, See, Definitions and fields, Rules, cases, nodes, required
// fields, endpoints) and function / term references (using, checking, do /
// undo, `as` SpecRefs, with, grounds) — in section order.
func collectNamedItems(doc *ast.Document) []namedItem {
	items := []namedItem{{Kind: "Subject", Name: doc.Subject, At: orStmt(doc.SubjectNameSpan, doc.SubjectSpan)}}
	for _, s := range doc.Sees {
		items = append(items, namedItem{"See alias", s.Alias, orStmt(s.AliasSpan, seeAt(s))}, namedItem{"See package", s.Package, orStmt(s.PackageSpan, seeAt(s))})
	}
	items = append(items, defNamedItems(doc.Defs)...)
	items = append(items, ruleNamedItems(doc.Rules)...)
	for _, c := range doc.AbstractCases {
		items = append(items, caseNamedItems(c)...)
	}
	for _, c := range doc.Cases {
		items = append(items, caseNamedItems(c)...)
	}
	for _, ep := range doc.Provides {
		items = append(items, namedItem{"Endpoint name", ep.Name, orStmt(ep.NameSpan, endpointAt(ep))})
		items = append(items, requireNamedItems(ep.Requires)...)
	}
	return items
}
