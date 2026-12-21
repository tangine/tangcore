//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what sectionDiagsKo — structural diagnostics of one section: unread lines, empty 주제, ordered numbering, names
package ko

import (
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// sectionDiagsKo reports a section's structural problems independent of
// statement grammar: every non-blank line that is not a list item in the tree
// (scan.UnreadLines, worded by unreadLineErrKo), a 주제 section without a
// statement, ordered-list numbering gaps, and malformed backtick names.
func sectionDiagsKo(sec scan.Section, items []scan.Item, path string) []error {
	var errs []error
	flat := flattenItemsKo(items)
	for _, ln := range scan.UnreadLines(sec.Lines, items) {
		errs = append(errs, unreadLineErrKo(ln, siblingIndentKo(flat, ln.No, indentKo(ln.Text)), path))
	}
	if sec.Name == "주제" && !hasLiveItemKo(items) {
		errs = append(errs, errAtKo(path, sec.HeaderNo, diag.CodeRequiredSection, "tangdown:주제 requires '이 문서는 `패키지` 의 `이름` 이다'"))
	}
	errs = append(errs, checkOrderedKo(items, path)...)
	return append(errs, checkNamesKo(items, path)...)
}
