//ff:func feature=tangdown type=parser control=sequence
//ff:what requireOrderedBody — error when a case/provides/internal body item is not a numbered list item
package parser

import "github.com/tangine/tangcore/go/pkg/diag"

// requireOrderedBody reports an error when child, a body item of a case,
// provides endpoint, or internal trigger (owner names which), uses the `- `
// marker: those bodies run in order, so a numbered item (`1. `, `2. `, …) is the
// only form.
func requireOrderedBody(child item, owner, path string) error {
	if child.Ordered {
		return nil
	}
	return errAt(path, child.Line, diag.CodeOrderedBody, "%s body item %q must be a numbered list item (`1. `, `2. `, …), not `- `", owner, child.Text)
}
