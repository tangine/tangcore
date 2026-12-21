//ff:func feature=tangdown type=parser control=sequence
//ff:what translatePosixClass — copies a POSIX class such as [:alpha:] inside [...], else takes the [ literally
package tgignore

import "strings"

// translatePosixClass returns the POSIX class ([:name:]) at byte j of glob
// as it is, or a literal "[" when none starts there.
func translatePosixClass(glob string, j int) (string, int) {
	if !strings.HasPrefix(glob[j:], "[:") {
		return `\[`, 1
	}
	end := strings.Index(glob[j+2:], ":]")
	if end < 0 {
		return `\[`, 1
	}
	n := 2 + end + 2
	return glob[j : j+n], n
}
