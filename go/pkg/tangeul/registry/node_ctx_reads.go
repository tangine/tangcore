//ff:func feature=tangdown type=util control=sequence
//ff:what nodeCtxReads — the context keys one case node reads: the checked case's, or its rule arguments
package registry

import (
	"fmt"
	"maps"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// nodeCtxReads returns the context keys node n of case caseName (document d
// of package p) reads when the case is judged: a checking node reads what
// the checked case reads (caseCtxReads; nothing when that case cannot be
// found — the document rules report it); any other node reads its own `{…}`
// arguments and, when it names no host function itself, those of the rule
// declaration of its name in p (ruleDecl). Grounds are not context keys —
// the rule function resolves them itself.
func nodeCtxReads(p *tangdownPackage, d *packageDoc, caseName string, n ast.Node, seen map[string]bool) []ctxRead {
	if n.Checking != nil {
		tp, owner, ok := caseTarget(p, d, n.Checking.Alias, n.Checking.Name)
		if !ok {
			return nil
		}
		if q := n.Quantifier; q != nil {
			reads := caseCtxReads(tp, owner, n.Checking.Name, maps.Clone(seen))
			return bindingReads(reads, *q)
		}
		return caseCtxReads(tp, owner, n.Checking.Name, seen)
	}
	via := fmt.Sprintf("rule %q of case %q", n.Name, caseName)
	out := argCtxReads(n.Args, via)
	if n.Using != nil {
		return out
	}
	if r := ruleDecl(p, n.Name); r != nil {
		out = append(out, argCtxReads(r.Args, via)...)
	}
	return out
}
