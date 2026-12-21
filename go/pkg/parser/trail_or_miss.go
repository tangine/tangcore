//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what trailOrMiss — settle a statement error as text left over (TGP-015), a broken form (TGP-014) or no form (TGP-013)
package parser

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// trailOrMiss settles the code of err, the error parsing it gave, when that is
// TGP-013 or TGP-014 at the item's own line (any other error — a nested
// item's among them — is returned as it is), by the meaning
// DIAGNOSTICS.ko.md gives the three codes — the KO parser settles its own the
// same way (trailOrMissKo):
//
//   - TGP-015: the item cut at a word boundary is a complete statement (try
//     accepts it, its nested items left out) and the text after the cut does
//     not open a clause or element of it (opensClause) — the longest such cut
//     wins; a nil try cuts nothing (a form whose last slot is free text
//     reports its own trailing text);
//   - TGP-014: otherwise, the item has one of the section's form keywords kws
//     as a bare word somewhere;
//   - TGP-013: otherwise — the item is no statement of the section.
//
// The message of err is kept for TGP-013 and TGP-014.
func trailOrMiss(it item, err error, try func(item) error, kws ...string) error {
	le, ok := err.(*lineError)
	if !ok || le.Line != it.Line || (le.Code != diag.CodeUnknownStatement && le.Code != diag.CodeSyntax) {
		return err
	}
	var cuts []int
	if try != nil {
		cuts = wordCuts(it.Text)
	}
	for i := len(cuts) - 1; i >= 0; i-- {
		cut := item{Text: strings.TrimSpace(it.Text[:cuts[i]]), Ordered: it.Ordered, Number: it.Number, Line: it.Line, Col: it.Col}
		rest := strings.TrimSpace(it.Text[cuts[i]:])
		if !opensClause(rest) && try(cut) == nil {
			return errAt(le.Path, le.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
		}
	}
	code := diag.CodeUnknownStatement
	if hasBareWord(it.Text, kws) {
		code = diag.CodeSyntax
	}
	return &lineError{Path: le.Path, Line: le.Line, Code: code, Msg: le.Msg}
}
