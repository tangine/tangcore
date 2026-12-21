//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what sourceMarker — the authored list marker of a body item ("N. " when numbered, else "- ")
package doc

// sourceMarker returns the list marker the authored line at off in src starts
// with, after its indentation: "N. " for a numbered item, "- " otherwise (or
// when off is past src). Case, provides and internal bodies are numbered lists,
// so mode 2 keeps each body item's authored number.
func sourceMarker(src []byte, off uint32) string {
	i := int(off)
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	start := i
	for i < len(src) && src[i] >= '0' && src[i] <= '9' {
		i++
	}
	if i > start && i+1 < len(src) && src[i] == '.' && src[i+1] == ' ' {
		return string(src[start:i]) + ". "
	}
	return "- "
}
