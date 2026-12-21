//ff:type feature=tangdown type=model
//ff:what funcSite — one alias-qualified TANGDOWN call site checked against Funcs
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// funcSite is one alias-qualified call site: a do statement (Label "do",
// Want funcKindDo, with its arguments and outputs) or a rule's using function
// — a case node or a tangdown:Rules entry (Label "rule", Want funcKindRule, with
// its `{…}` arguments, no outputs). Role names the call
// site in the kind-mismatch message; At is the statement's span.
type funcSite struct {
	At      ast.Span // the statement
	Label   string
	Role    string
	Ref     *ast.Ref
	Want    funcKind
	Args    []ast.DoArg
	Outputs []ast.DoOutput
}
