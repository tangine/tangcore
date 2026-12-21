//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what isNumberMarkerLike — detect a leading number followed by '.' or ')'
package parser

// isNumberMarkerLike reports whether trimmed starts with one or more digits
// immediately followed by '.' or ')' — an ordered-list marker shape ("1)",
// "1.x", "2.") that parseItemLine did not accept as "N. ".
func isNumberMarkerLike(trimmed string) bool {
	i := 0
	for i < len(trimmed) && trimmed[i] >= '0' && trimmed[i] <= '9' {
		i++
	}
	return i > 0 && i < len(trimmed) && (trimmed[i] == '.' || trimmed[i] == ')')
}
