//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what Encode — absorb Korean TANGEUL markdown into a fully tiled doc.Doc
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// Encode scans src with the shared scanner and parses it with the KO predicate-final
// parser, building both the ast.Document and a stream-order Block tiling in one pass:
// a SectionBlock per `## tango:` heading, a StmtBlock per statement (with its AST
// StmtRef), and — via mergeProseKo — a verbatim ProseBlock for every remaining byte.
// src becomes Doc.Source in full and Doc.Locale is stamped "ko". As in the EN
// parser, section-structure errors (malformed headers, then an unknown,
// duplicate, or out-of-order section) stop at once; statement errors are
// collected and returned together, one "path:N: message" per line in source
// order; the required 주제/사안 sections are checked last. The result must pass
// doc.VerifyTiling — the encoder's own gate — which is returned to the caller.
// A parse error is a diag.List: every diagnostic carries its TGP code (the
// same code the EN parser reports for the same problem) and its statement span.
func (KoCodec) Encode(src []byte, path string) (*doc.Doc, error) {
	lines := scan.ScanLines(src)
	_, secs := scan.ScanSections(lines)
	var errs []error
	for _, ln := range scan.MalformedHeaders(lines) {
		errs = append(errs, errAtKo(path, ln.No, diag.CodeSectionHeader, "malformed tango section header %q: expected `## tango:<이름>`", ln.Text))
	}
	if err := joinErrorsKo(append(errs, checkSectionsKo(secs, path))); err != nil {
		return nil, diagnosticsKo(err, src)
	}
	a := &ast.Document{Path: path}
	anchors, err := collectAnchorsKo(a, secs, path)
	if err == nil {
		err = requiredSectionsKo(a, secs, path)
	}
	if err != nil {
		return nil, diagnosticsKo(err, src)
	}
	d := &doc.Doc{
		AST:    a,
		Source: src,
		Blocks: mergeProseKo(anchors, len(src)),
		Locale: "ko",
	}
	return d, doc.VerifyTiling(d)
}
