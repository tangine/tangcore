//ff:func feature=tangdown type=parser control=sequence
//ff:what compilePatternKo — compile a KO sentence-form pattern from its notation
package ko

import "strings"

// compilePatternKo compiles a sentence-form pattern written in the notation
// of parsePatElemKo/parsePatSeqKo: blank-separated elements — kind letters
// (patKindsKo), keyword or particle slots (은/는, 한_번만/한번만), each with an
// optional :capture and ?/*/+ suffix — and parenthesized '|' alternatives.
// For example "N:alias 은/는? N:path 에서? 참조한다". A malformed pattern panics:
// patterns are fixed source constants checked by their tests.
func compilePatternKo(src string) *patKo {
	src = strings.NewReplacer("(", " ( ", ")", " ) ", "|", " | ").Replace(src)
	words := strings.Fields(src)
	p, i := parsePatAltKo(words, 0)
	if i != len(words) {
		panic("ko: unbalanced ')' in pattern")
	}
	return p
}
