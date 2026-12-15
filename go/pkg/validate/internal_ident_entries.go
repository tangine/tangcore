//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what internalIdentEntries — the function identifiers gen emits for tango:Internal entries
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// internalIdentEntries lists the unexported runner/handler function gen
// emits for every tango:Internal entry (on<Event><i> / tick<Case><i>).
func internalIdentEntries(doc *ast.Document) []goIdentEntry {
	out := make([]goIdentEntry, len(doc.Internals))
	for i, in := range doc.Internals {
		out[i] = goIdentEntry{Ident: internalFuncName(doc.Subject, in, i), Owner: fmt.Sprintf("internal entry #%d", i+1), At: internalAt(in)}
	}
	return out
}
