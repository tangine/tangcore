//ff:func feature=tango type=parser control=sequence
//ff:what needChildrenKo — require at least one non-struck nested item under a body-bearing statement
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// needChildrenKo returns an error at the statement's line when it has no
// non-struck nested item: struct definitions (field_decl+), endpoints
// (provides_body+), and internal triggers (internal_body+) need a body. msg is
// the EN-parallel message.
func needChildrenKo(it scan.Item, msg, path string) error {
	if hasLiveItemKo(it.Children) {
		return nil
	}
	return errAtKo(path, it.No, diag.CodeNestedItemsNeeded, "%s", msg)
}
