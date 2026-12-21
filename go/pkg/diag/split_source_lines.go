//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what splitSourceLines — split source bytes into lines without their newline (and a trailing \r)
package diag

import "strings"

// splitSourceLines splits src into lines, dropping each "\n" and a "\r"
// before it, so lines[n-1] is line n.
func splitSourceLines(src []byte) []string {
	lines := strings.Split(string(src), "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimSuffix(ln, "\r")
	}
	return lines
}
