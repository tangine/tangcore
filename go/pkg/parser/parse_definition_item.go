//ff:func feature=tangdown type=parser control=sequence
//ff:what parseDefinitionItem — parse a definition (parseDefinitionForm) and give it its statement position and name span
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseDefinitionItem parses one definition entry (parseDefinitionForm) and,
// when it parses, sets its statement position (stmtPos) and the span of its
// term name.
func parseDefinitionItem(it item, path string) (ast.Definition, error) {
	def, err := parseDefinitionForm(it, path)
	if err != nil {
		return def, err
	}
	_, _, def.NameSpan, _ = takeBacktickAt(it.Text, it.at())
	def.Col, def.EndLine, def.EndCol = stmtPos(it)
	return def, nil
}
