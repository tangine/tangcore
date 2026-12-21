//ff:func feature=tangdown type=parser control=selection
//ff:what refOfTokKo — the ast.Ref of a name-chain token (`f` or `alias`.`f`)
package ko

import "github.com/tangine/tangcore/go/pkg/ast"

// refOfTokKo turns a tkNameKo token of one or two names into an ast.Ref:
// `f` is a local name, `alias`.`f` a qualified one.
func refOfTokKo(t tokKo) ast.Ref {
	switch len(t.Parts) {
	case 1:
		return ast.Ref{Name: t.Parts[0]}
	default:
		return ast.Ref{Alias: t.Parts[0], Name: t.Parts[1]}
	}
}
