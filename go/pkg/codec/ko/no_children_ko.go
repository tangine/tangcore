//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what noChildrenKo — reject nested items under a statement that takes none
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// noChildrenKo returns an error at the first non-struck nested item of it when
// the statement takes no nested body, or nil (struck children are comments).
// The wording matches the EN parser. A silently ignored child would drop code.
func noChildrenKo(it scan.Item, path string) error {
	for _, ch := range it.Children {
		if !ch.Struck {
			return errAtKo(path, ch.No, diag.CodeNoNestedItems, "unexpected nested item %q: the statement at line %d (%q) takes no nested items", ch.Text, it.No, it.Text)
		}
	}
	return nil
}
