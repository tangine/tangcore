//ff:func feature=tango type=util control=sequence
//ff:what stepCtxReads — the context keys a do statement reads: its arguments and, when it first judges its condition case, that case's reads
package registry

import (
	"fmt"

	"github.com/toulminhq/tango/go/pkg/ast"
)

// stepCtxReads returns the context keys do statement e of document d of
// package p reads at its step: its `{…}` arguments (argCtxReads) and, when
// its condition case is judged here for the first time in the body (judged
// holds the cases judged at earlier steps — a body judges a case once, where
// it first appears as a condition, and reuses the result), the keys judging
// that case reads (caseCtxReads), placed at the condition. A condition case
// that cannot be found (an alias that names no TANGO package, a case that
// is not declared) reads nothing here — the document rules report it.
func stepCtxReads(p *tangoPackage, d *packageDoc, e *ast.Exec, judged map[string]bool) []ctxRead {
	out := argCtxReads(e.Args, "a do argument")
	if e.Node == "" || judged[e.NodeAlias+"\x00"+e.Node] {
		return out
	}
	judged[e.NodeAlias+"\x00"+e.Node] = true
	tp, owner, ok := caseTarget(p, d, e.NodeAlias, e.Node)
	if !ok {
		return out
	}
	for _, r := range caseCtxReads(tp, owner, e.Node, make(map[string]bool)) {
		r.Via = fmt.Sprintf("%s, judged here", r.Via)
		r.At = e.CondSpan
		out = append(out, r)
	}
	return out
}
