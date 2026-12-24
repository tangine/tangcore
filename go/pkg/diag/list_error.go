//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what List.Error — join every diagnostic's text onto its own line
package diag

import "strings"

// Error implements the error interface, joining every diagnostic's text onto
// its own line.
func (l List) Error() string {
	lines := make([]string, len(l))
	for i, d := range l {
		lines[i] = errorText(d)
	}
	return strings.Join(lines, "\n")
}
