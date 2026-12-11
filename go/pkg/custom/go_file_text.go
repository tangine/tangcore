//ff:func feature=custom type=util control=sequence
//ff:what goFile.text — AST 노드의 원문 문자열(go/types 없이 쓴 그대로)
package custom

import "go/ast"

// text returns the source text of node n exactly as written, from the
// byte offsets of its start and end.
func (f goFile) text(n ast.Node) string {
	return string(f.src[f.fset.Position(n.Pos()).Offset:f.fset.Position(n.End()).Offset])
}
