//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what hasFinalKo — report whether a statement has one of the given form keywords as a bare word anywhere
package ko

import "slices"

// hasFinalKo reports whether one of finals — the sentence-final keywords of
// the section's statement forms — is a bare word of toks anywhere, not only at
// the end where its form puts it.
func hasFinalKo(toks []tokKo, finals []string) bool {
	for _, t := range toks {
		if t.Kind == tkWordKo && slices.Contains(finals, t.Text) {
			return true
		}
	}
	return false
}
