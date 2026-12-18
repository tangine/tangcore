//ff:func feature=tango type=parser control=selection
//ff:what applySection — parse one section and append its result onto a Document
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// applySection dispatches sec by name to its section parser and appends the
// parsed result onto doc.
func applySection(doc *ast.Document, sec section, path string) error {
	switch sec.Name {
	case "Subject":
		subject, err := parseSubjectSection(sec, path)
		if err != nil {
			return err
		}
		doc.Subject, doc.Package = subject.Subject, subject.Package
		doc.SubjectSpan, doc.PackageSpan, doc.SubjectNameSpan = subject.SubjectSpan, subject.PackageSpan, subject.SubjectNameSpan
	case "See":
		sees, err := parseSeeSection(sec, path)
		if err != nil {
			return err
		}
		doc.Sees = append(doc.Sees, sees...)
	case "Definitions":
		defs, err := parseDefinitionsSection(sec, path)
		if err != nil {
			return err
		}
		doc.Defs = append(doc.Defs, defs...)
	case "Rules":
		rules, err := parseRulesSection(sec, path)
		if err != nil {
			return err
		}
		doc.Rules = append(doc.Rules, rules...)
	case "Cases":
		cases, abstract, err := parseCasesSection(sec, path)
		if err != nil {
			return err
		}
		doc.Cases = append(doc.Cases, cases...)
		doc.AbstractCases = append(doc.AbstractCases, abstract...)
	case "Systems":
		items, err := parseItems(sec.Lines, sec.LineOffset, path)
		if err != nil {
			return err
		}
		doc.Systems, err = parseSystems(items, path, sec.HeaderLine)
		return err
	case "Provides":
		eps, err := parseProvidesSection(sec, path)
		if err != nil {
			return err
		}
		doc.Provides = append(doc.Provides, eps...)
	case "Internal":
		ins, err := parseInternalSection(sec, path)
		if err != nil {
			return err
		}
		doc.Internals = append(doc.Internals, ins...)
	}
	return nil
}
