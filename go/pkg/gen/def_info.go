//ff:type feature=tangdown type=codegen
//ff:what defInfo — how one Definitions entry compiled to Go (const/Spec identifiers, kind)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// defInfo records how a tangdown:Definitions entry was compiled to Go: its
// constant identifier (ConstDef only), its derived Spec variable
// identifier (ConstDef with a SpecRef only), and its original Kind.
type defInfo struct {
	Const string
	Spec  string
	Kind  ast.DefKind
}
