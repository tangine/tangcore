//ff:func feature=tangdown type=codegen control=sequence
//ff:what renderInternalOn — writes an unexported do func handling an on-event trigger
package gen

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderInternalOn writes an unexported do func
// func(ctx tangine.Context, backing tangine.Backing) error for an "on <event>"
// trigger: one execution of its do statements in written order (writeDoBody),
// once keys owned by the handler's function name. Wiring the handler to its
// actual event source is left as a TODO — tangdown only declares the event name,
// not a transport.
func renderInternalOn(w *strings.Builder, subject string, in ast.Internal, idx int) {
	fnName := internalFuncName("on", subject, in.Event, idx)
	fmt.Fprintf(w, "// %s handles the %q event. TODO: wire this to the event source.\n", fnName, in.Event)
	fmt.Fprintf(w, "func %s(ctx tangine.Context, backing tangine.Backing) error {\n", fnName)
	writeDoBody(w, subject, fnName, orderBodySteps(nil, in.Execs))
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
