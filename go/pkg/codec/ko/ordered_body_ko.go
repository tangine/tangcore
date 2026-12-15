//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what orderedBodyKo — require numbered list items in a 사안/업무/내부 body
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// orderedBodyKo reports every non-struck body child of a 사안, 업무, or 내부 head
// (owner names which) that uses the `- ` marker: those bodies run in order, so
// a numbered item (`1. `, `2. `, …) is the only form. It mirrors
// parser.requireOrderedBody.
func orderedBodyKo(children []scan.Item, owner, path string) []error {
	var errs []error
	for _, ch := range children {
		if !ch.Struck && !ch.Ordered {
			errs = append(errs, errAtKo(path, ch.No, diag.CodeOrderedBody, "%s 본문 항목 %q 은 번호 목록(`1. `, `2. `, …)이어야 한다 — `- ` 는 쓸 수 없다", owner, ch.Text))
		}
	}
	return errs
}
