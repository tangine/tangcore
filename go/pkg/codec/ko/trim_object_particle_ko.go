//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what trimObjectParticleKo — strip an attached 을/를 from the end of a name word
package ko

import "strings"

// trimObjectParticleKo strips an attached object particle 을 or 를 from the end
// of word, reporting whether one was stripped and something is left before it.
func trimObjectParticleKo(word string) (string, bool) {
	for _, p := range []string{"을", "를"} {
		if b, ok := strings.CutSuffix(word, p); ok && b != "" {
			return b, true
		}
	}
	return word, false
}
