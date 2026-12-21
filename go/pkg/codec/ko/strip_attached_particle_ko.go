//ff:func feature=tangdown type=parser control=sequence
//ff:what stripAttachedParticleKo — drop a particle written flush against a literal when it is unambiguous
package ko

import (
	"strings"
	"unicode/utf8"
)

// stripAttachedParticleKo drops a particle of the {batchim, open} allomorph
// pair written flush against the end of s (`650을`, `VIP와`, `마을을`). After a
// non-Hangul character either allomorph is dropped. After a Hangul syllable the
// particle is part of the word unless hangulOK and the 받침 rule selects exactly
// that allomorph — so `마을` stays `마을` (마 takes 를, not 을) while `마을을`
// becomes `마을`. A bare particle (nothing before it) is kept.
func stripAttachedParticleKo(s, batchim, open string, hangulOK bool) string {
	suffix := batchim
	if !strings.HasSuffix(s, suffix) {
		suffix = open
	}
	prefix, ok := strings.CutSuffix(s, suffix)
	if !ok || prefix == "" {
		return s
	}
	r, _ := utf8.DecodeLastRuneInString(prefix)
	if !isHangulKo(r) {
		return prefix
	}
	if hangulOK && josaFor(prefix, batchim, open) == suffix {
		return prefix
	}
	return s
}
