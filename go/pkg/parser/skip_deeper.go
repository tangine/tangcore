//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what skipDeeper — advance past entries indented deeper than a base indent
package parser

// skipDeeper returns the first index at or after i whose entry is not indented
// deeper than base (len(entries) if none remains).
func skipDeeper(entries []lineEntry, i, base int) int {
	for i < len(entries) && entries[i].Indent > base {
		i++
	}
	return i
}
