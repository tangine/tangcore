//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what List — static effect summary of a whole document: every provides and internal body do statement
package effects

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// List returns the static effect summary of doc: the do statements of every
// tangdown:Provides endpoint body in declaration order, then those of every
// tangdown:Internal trigger body (owner `internal line N`) in declaration order,
// each body in source order. A document without do statements yields an
// empty, non-nil slice.
func List(doc *ast.Document) []Entry {
	entries := []Entry{}
	for _, ep := range doc.Provides {
		entries = append(entries, execEntries(fmt.Sprintf("provides %q", ep.Name), ep.Execs)...)
	}
	for _, in := range doc.Internals {
		entries = append(entries, execEntries(fmt.Sprintf("internal line %d", in.Line), in.Execs)...)
	}
	return entries
}
