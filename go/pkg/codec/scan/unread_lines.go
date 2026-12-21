//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what UnreadLines — list a section's non-blank lines that did not become a list item
package scan

import "strings"

// UnreadLines returns the non-blank lines of a section that ScanItems did not
// place in its item tree: unmarked text, other list markers (`* `, `+ `, `1) `,
// `-x`, `-<tab>`), non-heading `#` lines, fenced blocks, and items dropped for a
// shallower-than-sibling indent. Executable sections hold only list items, so
// the codec reports each one at its line number instead of dropping it.
func UnreadLines(lines []Line, items []Item) []Line {
	seen := map[int]bool{}
	itemLineNos(items, seen)
	var unread []Line
	for _, ln := range lines {
		if strings.TrimSpace(ln.Text) != "" && !seen[ln.No] {
			unread = append(unread, ln)
		}
	}
	return unread
}
