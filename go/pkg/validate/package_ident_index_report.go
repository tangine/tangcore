//ff:func feature=tangdown type=validator control=sequence
//ff:what packageIdentIndex.report — the TGV-025 error of one cross-document collision, once per owner pair
package validate

import "github.com/tangine/tangcore/go/pkg/diag"

// report returns the TGV-025 error, at e's line of the document at path, of e
// becoming the same Go identifier as prev of an earlier document: `<owner>
// becomes Go identifier "x", colliding with <owner> of <path>`. A pair of
// owners already reported (a case yields three identifiers) returns nil.
func (x *packageIdentIndex) report(path string, e goIdentEntry, prev packageIdent) error {
	key := [2]string{prev.Path + "\x00" + prev.Entry.Owner, path + "\x00" + e.Owner}
	if x.reported[key] {
		return nil
	}
	x.reported[key] = true
	return errAt(path, e.At, diag.CodeIdentCollision, "%s becomes Go identifier %q, colliding with %s of %s", e.Owner, e.Ident, prev.Entry.Owner, prev.Path)
}
