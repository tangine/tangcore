//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what execEntries — the Entries of one body's do statements, in source order
package effects

import "github.com/tangine/tangcore/go/pkg/ast"

// execEntries returns one Entry per do statement of execs, owned by owner, in
// source order. A statement of another kind (undo/run, which only a legacy
// AST can carry and Validate rejects) has no effect entry and is skipped. A
// condition case of another TANGDOWN package is written "alias.case". Func keeps
// the reference's alias and name only, not its source span (Entry carries no
// position).
func execEntries(owner string, execs []ast.Exec) []Entry {
	entries := []Entry{}
	for _, e := range execs {
		if e.Kind != ast.DoExec {
			continue
		}
		cond := e.Node
		if e.NodeAlias != "" {
			cond = e.NodeAlias + "." + e.Node
		}
		entries = append(entries, Entry{Owner: owner, Func: ast.Ref{Alias: e.Func.Alias, Name: e.Func.Name}, Once: e.Once, Case: cond, Unless: e.Unless, Certainty: e.Certainty})
	}
	return entries
}
