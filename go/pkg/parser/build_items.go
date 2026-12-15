//ff:func feature=tango type=parser control=iteration dimension=1 pattern=recursive
//ff:what buildItems — recursively build a nested item tree from list-item entries, reporting misindented siblings
package parser

import "github.com/toulminhq/tangocore/go/pkg/diag"

// buildItems consumes entries at their first item's indent level as siblings,
// recursively parsing each item's deeper-indented follower lines as Children.
// An entry indented less than its first sibling (but still inside the parent)
// belongs to no list level; it and its deeper followers are reported, never
// silently dropped.
func buildItems(entries []lineEntry, path string) ([]item, []error) {
	if len(entries) == 0 {
		return nil, nil
	}
	baseIndent := entries[0].Indent
	var items []item
	var errs []error
	i := 0
	for i < len(entries) {
		e := entries[i]
		i++
		if e.Indent != baseIndent {
			errs = append(errs, errAt(path, e.Line, diag.CodeListIndent, "list item indented %d, but its first sibling is indented %d: %q", e.Indent, baseIndent, e.Text))
			i = skipDeeper(entries, i, baseIndent)
			continue
		}
		it := newItem(e)
		if err := checkItemNames(it, path); err != nil {
			errs = append(errs, err)
		}
		childStart := i
		i = skipDeeper(entries, i, baseIndent)
		children, childErrs := buildItems(entries[childStart:i], path)
		it.Children = children
		errs = append(errs, childErrs...)
		items = append(items, it)
	}
	return items, errs
}
