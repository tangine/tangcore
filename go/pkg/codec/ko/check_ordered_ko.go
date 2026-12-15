//ff:func feature=tango type=parser control=iteration dimension=1 pattern=recursive
//ff:what checkOrderedKo — verify ordered list numbering is 1-based and contiguous at every level
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkOrderedKo verifies that, within each sibling list (at every nesting
// level), ordered ("N. ") items are numbered 1, 2, 3, ... in appearance order,
// mirroring parser.checkOrderedSiblings. Struck (`~~…~~`) items are comments:
// like the EN parser (which filters them first) they and their children take
// no number. Each gap or wrong start is reported.
func checkOrderedKo(items []scan.Item, path string) []error {
	var errs []error
	expect := 1
	for _, it := range items {
		if it.Struck {
			continue
		}
		if it.Ordered && it.Index != expect {
			errs = append(errs, errAtKo(path, it.No, diag.CodeListNumber, "ordered list item numbered %d, expected %d", it.Index, expect))
		}
		if it.Ordered {
			expect++
		}
		errs = append(errs, checkOrderedKo(it.Children, path)...)
	}
	return errs
}
