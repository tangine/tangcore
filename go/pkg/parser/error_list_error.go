//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what errorList.Error — join every collected diagnostic onto its own line
package parser

import "strings"

// Error implements the error interface, joining every collected diagnostic
// onto its own line.
func (l *errorList) Error() string {
	lines := make([]string, len(l.errs))
	for i, e := range l.errs {
		lines[i] = e.Error()
	}
	return strings.Join(lines, "\n")
}
