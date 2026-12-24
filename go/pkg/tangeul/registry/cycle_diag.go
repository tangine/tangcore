//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what cycleDiag — the TGV-027 of a checking cycle that spans documents and touches the checked package
package registry

import (
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// cycleDiag words the checking cycle cyc (graph keys from its re-entry case
// back to it) as a TGV-027 located at its first case declared in the checked
// package. ok is false when the cycle stays inside one document (the
// single-document rule reports it) or touches no document of the checked
// package (that package's own check reports it).
func cycleDiag(g *checkingGraph, cyc []string) (diagnostic.Diagnostic, bool) {
	first := g.Vertices[cyc[0]]
	var at *caseVertex
	spans := false
	labels := make([]string, len(cyc))
	for i, key := range cyc {
		v := g.Vertices[key]
		labels[i] = strconv.Quote(v.Label)
		spans = spans || v.Doc != first.Doc
		if at == nil && v.Root {
			at = &v
		}
	}
	if !spans || at == nil {
		return diagnostic.Diagnostic{}, false
	}
	return located(diag.Errorf(diag.CodeCycle, at.Path, 0, "checking cycle across documents at %q: %s", at.Label, strings.Join(labels, " -> ")), at.At, ast.Span{}), true
}
