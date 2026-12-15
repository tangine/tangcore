//ff:func feature=tango type=validator control=selection
//ff:what gateWarning — the advisory for one do statement's certainty gate outside (50%, 100%]
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// gateWarning returns the warning for e's certainty gate when it can never pass
// or always passes (certaintyGateReach); owner (`case "x"`, `provides "x"` or `internal line N`)
// prefixes the message. ok is false when e has no gate or the gate is in range.
func gateWarning(path, owner string, e ast.Exec) (diag.Diagnostic, bool) {
	if e.Certainty == nil {
		return diag.Diagnostic{}, false
	}
	never, always := certaintyGateReach(*e.Certainty)
	switch {
	case never:
		return warnAt(path, execAt(e), diag.CodeGateNeverPasses, "%s gate 'if %s %d%% certain' never passes: a handler fires only above 50%% certain",
			owner, e.Certainty.Op, e.Certainty.Percent), true
	case always:
		return warnAt(path, execAt(e), diag.CodeGateAlwaysPasses, "%s gate 'if %s %d%% certain' always passes: a handler fires only above 50%% certain",
			owner, e.Certainty.Op, e.Certainty.Percent), true
	default:
		return diag.Diagnostic{}, false
	}
}
