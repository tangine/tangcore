//ff:func feature=tangdown type=parser control=sequence
//ff:what parseItems — build, filter, and validate a section's item tree
package parser

// parseItems turns a section's raw content lines into a validated item
// tree: read the list-item lines (every other non-blank line is an error),
// build the nested list structure, drop strikethrough comment items, then
// verify ordered-list numbering. The tree is returned even when err is
// non-nil so callers can keep checking the remaining items.
func parseItems(lines []string, lineOffset int, path string) ([]item, error) {
	entries, errs := entriesFromLines(lines, lineOffset, path)
	items, treeErrs := buildItems(entries, path)
	errs = append(errs, treeErrs...)
	items = filterStruck(items)
	if err := checkOrderedSiblings(items, path); err != nil {
		errs = append(errs, err)
	}
	return items, joinErrors(errs)
}
