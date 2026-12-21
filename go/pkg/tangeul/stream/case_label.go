//ff:func feature=tangdown type=util control=sequence
//ff:what caseLabel — the name of case caseIdx for error messages, or its index when unknown
package stream

import "fmt"

// caseLabel names case caseIdx of the document being written so a reference
// error says which case it is in; without the document (unit tests) or for an
// out-of-range index it falls back to "#<index>".
func caseLabel(e *enc, caseIdx int) string {
	if e.ast == nil || caseIdx < 0 || caseIdx >= len(e.ast.Cases) {
		return fmt.Sprintf("#%d", caseIdx)
	}
	return e.ast.Cases[caseIdx].Name
}
