//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what classifyRunKo — classify a bare run as number, percent, or word, peeling a particle written flush after a non-Hangul character
package ko

import (
	"strings"
	"unicode/utf8"
)

// classifyRunKo turns one bare run of a statement (text between delimiter
// units and blanks) into tokens: a number (isNumberKo), an integer percent
// (75% → tkPercentKo "75"), or a word. A particle of attachedParticlesKo
// written flush after a non-Hangul character is peeled into its own word
// (`650과` → 650, 과; `VIP와` → VIP, 와); after a Hangul syllable it stays.
func classifyRunKo(run string) []tokKo {
	for _, p := range attachedParticlesKo {
		prefix, ok := strings.CutSuffix(run, p)
		if !ok || prefix == "" {
			continue
		}
		if r, _ := utf8.DecodeLastRuneInString(prefix); !isHangulKo(r) {
			return append(classifyRunKo(prefix), tokKo{Kind: tkWordKo, Text: p})
		}
		break
	}
	if digits, ok := strings.CutSuffix(run, "%"); ok && isDigitsKo(digits) {
		return []tokKo{{Kind: tkPercentKo, Text: digits}}
	}
	if isNumberKo(run) {
		return []tokKo{{Kind: tkNumberKo, Text: run}}
	}
	return []tokKo{{Kind: tkWordKo, Text: run}}
}
