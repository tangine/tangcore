//ff:func feature=tango type=parser control=iteration dimension=1 pattern=recursive
//ff:what checkNamesKo — report malformed backtick names in every non-struck item of a tree
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkNamesKo walks the non-struck items of a section tree (a struck item's
// whole subtree is a comment) and reports each statement whose backtick names
// are malformed (firstBadNameKo), worded like the EN parser, at the item's line.
func checkNamesKo(items []scan.Item, path string) []error {
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		if name, reason, bad := firstBadNameKo(it.Text); bad {
			errs = append(errs, errAtKo(path, it.No, diag.CodeNameForm, "invalid name %q: %s", name, reason))
		}
		errs = append(errs, checkNamesKo(it.Children, path)...)
	}
	return errs
}
