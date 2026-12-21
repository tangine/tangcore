//ff:type feature=tangdown type=model
//ff:what Entry — one do statement of a provides or internal body in the effect summary
package effects

import "github.com/tangine/tangcore/go/pkg/ast"

// Entry is one do statement in the static effect summary: the statement of a
// provides endpoint or internal trigger body, with its owner, its function,
// its once guard and its condition. Case is the condition case ("" for an
// unconditional do, which always fires; "alias.case" for a case of another
// TANGDOWN package); Unless marks a negated condition
// (fires when Case is not established); Certainty is the condition's
// certainty gate (nil = none). Entry carries no source line of the statement,
// so summaries of the same document reached by different routes compare
// equal.
type Entry struct {
	Owner     string // `provides "name"` or `internal line N`
	Func      ast.Ref
	Once      bool
	Case      string
	Unless    bool
	Certainty *ast.Certainty
}
