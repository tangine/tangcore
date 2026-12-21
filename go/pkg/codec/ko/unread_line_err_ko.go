//ff:func feature=tangdown type=parser control=sequence
//ff:what unreadLineErrKo — build the diagnostic for one unread section line
package ko

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

// unreadLineErrKo builds the diagnostic for a section line that did not become
// an item, worded like the EN parser: a well-formed `- ` / `N. ` item that was
// dropped for a shallower indent than its first sibling (siblingIndent) reports
// both indents; anything else reports unreadReasonKo.
func unreadLineErrKo(ln scan.Line, siblingIndent int, path string) error {
	trimmed := strings.TrimSpace(ln.Text)
	lines := scan.ScanLines([]byte(ln.Text))
	if items, _ := scan.ScanItems(lines); len(items) == 1 {
		return errAtKo(path, ln.No, diag.CodeListIndent, "list item indented %d, but its first sibling is indented %d: %q", items[0].Indent, siblingIndent, trimmed)
	}
	return errAtKo(path, ln.No, diag.CodeUnreadableLine, "unreadable line in tangdown section: %s: %q", unreadReasonKo(trimmed), trimmed)
}
