//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what trailOrMissKo — settle a KO statement error as text left over (TGP-015), a broken form (TGP-014) or no form (TGP-013)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// trailOrMissKo settles the code of err, the error parsing it gave, when that
// is TGP-013 or TGP-014 at the item's own line (any other error — a nested
// item's among them — is returned as it is), by the meaning DIAGNOSTICS.ko.md
// gives the three codes — the EN parser settles its own the same way
// (parser.trailOrMiss):
//
//   - TGP-015: the item cut after one of its tokens is a complete statement
//     (try accepts it, its nested items left out) and the tokens after the
//     cut do not open a clause or element of it (opensClauseKo) — the longest
//     such cut wins;
//   - TGP-014: otherwise, the item has one of the section's sentence-final
//     keywords finals as a bare word somewhere;
//   - TGP-013: otherwise — the item is no statement of the section.
//
// The message of err is kept for TGP-013 and TGP-014.
func trailOrMissKo(it scan.Item, err error, try func(scan.Item) error, finals ...string) error {
	pe, ok := err.(*posErrorKo)
	if !ok || pe.Line != it.No || (pe.Code != diag.CodeUnknownStatement && pe.Code != diag.CodeSyntax) {
		return err
	}
	toks, ok := tokenizeKo(it.Text)
	if !ok {
		return err
	}
	for i := len(toks) - 1; i >= 1; i-- {
		cut := it
		cut.Text, cut.Children = it.Text[:toks[i-1].End], nil
		if !opensClauseKo(toks[i:]) && try(cut) == nil {
			return errAtKo(pe.Path, pe.Line, diag.CodeTrailingText, "unexpected trailing text: %q", it.Text[toks[i].Off:])
		}
	}
	code := diag.CodeUnknownStatement
	if hasFinalKo(toks, finals) {
		code = diag.CodeSyntax
	}
	return &posErrorKo{Path: pe.Path, Line: pe.Line, Code: code, Msg: pe.Msg}
}
