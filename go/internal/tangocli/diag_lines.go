//ff:func feature=cli type=command control=iteration dimension=1
//ff:what diagLines — the check output lines of sorted diagnostics, a line equal to the one before dropped
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/diag"

// diagLines formats every diagnostic of the sorted list l (formatDiag) and
// drops a line equal to the one before it: two package checks of one
// directory tree can report the same diagnostic (a package load cycle seen
// from each package on it), and it is printed once.
func diagLines(l diag.List) []string {
	var lines []string
	for _, d := range l {
		line := formatDiag(d)
		if len(lines) > 0 && lines[len(lines)-1] == line {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}
