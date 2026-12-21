//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what trimIgnoreTrailingSpaces — removes a pattern line's trailing spaces, keeping a backslash-escaped one
package tgignore

// trimIgnoreTrailingSpaces returns line without its trailing spaces; a
// character escaped with a backslash (an escaped space included) is kept.
func trimIgnoreTrailingSpaces(line string) string {
	end := 0
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) {
			i++
			end = i + 1
			continue
		}
		if line[i] != ' ' {
			end = i + 1
		}
	}
	return line[:end]
}
