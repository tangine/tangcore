//ff:func feature=tangdown type=parser control=sequence
//ff:what rejectChildren — error when a statement that takes no nested items has some
package parser

import "github.com/tangine/tangcore/go/pkg/diag"

// rejectChildren reports an error at the first nested item of it when it has
// any: the statement it parsed (a leaf statement, one-line condition, or host
// rule) takes no nested items, and silently dropping them would lose code.
func rejectChildren(it item, path string) error {
	if len(it.Children) == 0 {
		return nil
	}
	return errAt(path, it.Children[0].Line, diag.CodeNoNestedItems, "unexpected nested item %q: the statement at line %d (%q) takes no nested items", it.Children[0].Text, it.Line, it.Text)
}
