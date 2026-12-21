//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what malformedHeaderErrors — report every line that looks like a tangdown section header but is malformed
package parser

import "github.com/tangine/tangcore/go/pkg/diag"

// malformedHeaderErrors returns one error per line that isMalformedTangdownHeader
// flags, in line order, wherever it sits (inside or outside a section).
func malformedHeaderErrors(lines []string, path string) []error {
	var errs []error
	for i, line := range lines {
		if isMalformedTangdownHeader(line) {
			errs = append(errs, errAt(path, i+1, diag.CodeSectionHeader, "malformed tangdown section header %q: expected `## tangdown:<Name>`", line))
		}
	}
	return errs
}
