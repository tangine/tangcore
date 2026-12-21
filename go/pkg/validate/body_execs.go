//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what bodyExecs — every provides and internal body statement with its owner prefix, in document order
package validate

import (
	"fmt"
	"slices"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// bodyExecs lists the execution statements of every provides endpoint body
// (owner `provides "x"`) and then of every internal trigger body (owner
// `internal line N`, the parsers' prefix), each in source order.
func bodyExecs(doc *ast.Document) []ownedExec {
	var out []ownedExec
	for _, s := range doc.Systems {
		for _, e := range slices.Concat(s.Observations, s.Actions) {
			out = append(out, ownedExec{Owner: fmt.Sprintf("system %q", s.Name), Exec: e})
		}
	}
	for _, ep := range doc.Provides {
		for _, e := range ep.Execs {
			out = append(out, ownedExec{Owner: fmt.Sprintf("provides %q", ep.Name), Exec: e})
		}
	}
	for _, in := range doc.Internals {
		for _, e := range in.Execs {
			out = append(out, ownedExec{Owner: internalOwner(in), Exec: e})
		}
	}
	return out
}
