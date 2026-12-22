//ff:func feature=tangdown type=codegen control=sequence
//ff:what renderEndpoint — writes one Provides entry as an exported do func
package gen

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderEndpoint writes one Provides entry as an exported do func
// func(ctx tangine.Context, backing tangine.Backing) error whose body runs the
// endpoint's is-required checks and do statements in written order
// (writeDoBody), once keys owned by the endpoint name.
func renderEndpoint(w *strings.Builder, subject string, ep ast.Endpoint) {
	fmt.Fprintf(w, "// Tangdown provides %q\n", ep.Name)
	fmt.Fprintf(w, "func %s(ctx tangine.Context, backing tangine.Backing) error {\n", goIdentExported(ep.Name))
	writeDoBody(w, subject, ep.Name, orderBodySteps(ep.Requires, ep.Execs))
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
