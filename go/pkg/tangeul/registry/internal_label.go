//ff:func feature=tango type=util control=sequence
//ff:what internalLabel — how a message names an internal body: its event or its interval
package registry

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// internalLabel names internal body in for a message: "internal on <event>"
// or "internal every <interval>".
func internalLabel(in ast.Internal) string {
	if in.Kind == ast.OnEvent {
		return fmt.Sprintf("internal on %s", in.Event)
	}
	return fmt.Sprintf("internal every %s", in.Interval)
}
