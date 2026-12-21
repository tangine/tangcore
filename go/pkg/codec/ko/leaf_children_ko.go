//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what leafChildrenKo — reject nested items under each non-struck body child of a case/endpoint/trigger
package ko

import "github.com/tangine/tangcore/go/pkg/codec/scan"

// leafChildrenKo checks the body children of a case, endpoint, or internal
// trigger: each body statement is a leaf and takes no nested items.
func leafChildrenKo(children []scan.Item, path string) []error {
	var errs []error
	for _, ch := range children {
		if !ch.Struck {
			errs = append(errs, noChildrenKo(ch, path))
		}
	}
	return errs
}
