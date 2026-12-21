//ff:func feature=tangdown type=parser control=sequence
//ff:what isHangulKo — report whether a rune is a Hangul syllable or jamo
package ko

// isHangulKo reports whether r is a Hangul syllable (U+AC00–D7A3) or a Hangul
// jamo (U+1100–11FF, U+3130–318F) — the letters a stray Korean word is made of.
func isHangulKo(r rune) bool {
	return (r >= 0xAC00 && r <= 0xD7A3) || (r >= 0x1100 && r <= 0x11FF) || (r >= 0x3130 && r <= 0x318F)
}
