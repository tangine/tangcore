//ff:func feature=tango type=util control=selection
//ff:what internalFuncName — the function name gen emits for the idx-th Internal entry of document subject (mirror of gen's)
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// internalFuncName mirrors gen.InternalFuncName: tick<Doc><FirstCondition><idx>
// for an `every` runner, seeded from the condition case of its first do
// statement (seed "tick" when there is none or it is unconditional),
// on<Doc><Event><idx> (or on<idx> when the document name and the event have
// no identifier) for an `on` handler. <Doc><Seed> is the exported identifier
// of the document name subject followed by the seed.
func internalFuncName(subject string, in ast.Internal, idx int) string {
	switch {
	case in.Kind == ast.EveryTick && len(in.Execs) > 0 && in.Execs[0].Node != "":
		return fmt.Sprintf("tick%s%d", goIdentExported(subject+" "+in.Execs[0].Node), idx)
	case in.Kind == ast.EveryTick:
		return fmt.Sprintf("tick%s%d", goIdentExported(subject+" tick"), idx)
	case goIdentExported(subject+" "+in.Event) == "_":
		return fmt.Sprintf("on%d", idx)
	default:
		return fmt.Sprintf("on%s%d", goIdentExported(subject+" "+in.Event), idx)
	}
}
