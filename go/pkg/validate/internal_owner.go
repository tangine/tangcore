//ff:func feature=tango type=util control=sequence
//ff:what internalOwner — the `internal line N` message prefix of an internal trigger
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// internalOwner returns the message prefix of an internal trigger, `internal
// line N` — the same prefix the parsers use for its body errors.
func internalOwner(in ast.Internal) string {
	return fmt.Sprintf("internal line %d", in.Line)
}
