//ff:func feature=tango type=parser control=iteration dimension=1 pattern=error-collection
//ff:what ParseSource — parse TANGEUL v0.3 markdown source into a Document
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// ParseSource parses TANGEUL v0.3 markdown source (src) into an ast.Document.
// path is used only for error messages ("path:line: message"). A leading
// UTF-8 BOM is ignored. Section-structure errors (malformed headers, unknown,
// out-of-order or duplicate sections) stop parsing at once; item errors are
// collected across all sections and returned together, one "path:line:
// message" per line in source order. The returned error is a diag.List: every
// diagnostic carries its TGP code and the span of its statement in src.
func ParseSource(src, path string) (*ast.Document, error) {
	src = strings.TrimPrefix(src, "\uFEFF")
	lines := maskFenceBodies(splitLines(src))
	secs, err := splitSections(lines, path)
	if err != nil {
		return nil, diagnostics(err, src)
	}
	if err := checkSectionOrder(secs, path); err != nil {
		return nil, diagnostics(err, src)
	}
	doc := &ast.Document{Path: path}
	var errs []error
	for _, sec := range secs {
		errs = appendError(errs, applySection(doc, sec, path))
	}
	if err := joinErrors(errs); err != nil {
		return nil, diagnostics(err, src)
	}
	if err := checkRequiredSections(doc, secs, path); err != nil {
		return nil, diagnostics(err, src)
	}
	return doc, nil
}
