//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what malformedHeaderErrors — report every line that looks like a tango section header but is malformed
package parser

import "github.com/toulminhq/tangocore/go/pkg/diag"

// malformedHeaderErrors returns one error per line that isMalformedTangoHeader
// flags, in line order, wherever it sits (inside or outside a section).
func malformedHeaderErrors(lines []string, path string) []error {
	var errs []error
	for i, line := range lines {
		if isMalformedTangoHeader(line) {
			errs = append(errs, errAt(path, i+1, diag.CodeSectionHeader, "malformed tango section header %q: expected `## tango:<Name>`", line))
		}
	}
	return errs
}
