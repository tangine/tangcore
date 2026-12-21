//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parsePatElemKo — compile one element word of the KO pattern notation (kind letter or keyword slot, with :cap and ?/*/+)
package ko

import "strings"

// parsePatElemKo compiles one element of the pattern notation: a kind letter
// of patKindsKo, or a keyword/particle slot "a/b" whose alternatives are
// matched as whole bare words ('_' joins a multi-word keyword: 한_번만 is the
// two words 한 번만). A ":name" suffix records a capture; a final '?', '*' or
// '+' makes the element optional, repeated, or repeated at least once.
func parsePatElemKo(w string) *patKo {
	if q := w[len(w)-1]; len(w) > 1 && strings.IndexByte("?*+", q) >= 0 {
		return repeatPatKo(parsePatElemKo(w[:len(w)-1]), q)
	}
	w, capName, _ := strings.Cut(w, ":")
	if k, ok := patKindsKo[w]; ok {
		k.Cap = capName
		return &k
	}
	p := &patKo{Op: 'w', Cap: capName}
	for _, alt := range strings.Split(w, "/") {
		p.Words = append(p.Words, strings.Split(alt, "_"))
	}
	return p
}
