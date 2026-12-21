//ff:func feature=tangdown type=codegen control=sequence
//ff:what tickFuncName — builds a unique unexported name for an every-ticker runner (tick<Doc><Seed><idx>)
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tickFuncName builds a unique unexported name for an "every" ticker
// runner: "tick", then the exported identifier of the document name subject
// followed by the seed — the condition case of its first do statement, or
// "tick" when there is no do statement or the first one is unconditional —
// and the Internal's document index. The document name keeps the runners of
// the documents of one package apart (a package's document names are unique,
// TGV-031); the index keeps those of one document apart.
func tickFuncName(subject string, in ast.Internal, idx int) string {
	seed := "tick"
	if len(in.Execs) > 0 && in.Execs[0].Node != "" {
		seed = in.Execs[0].Node
	}
	return fmt.Sprintf("tick%s%d", goIdentExported(subject+" "+seed), idx)
}
