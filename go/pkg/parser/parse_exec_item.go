//ff:func feature=tango type=parser control=sequence
//ff:what parseExecItem — parse an exec statement (parseExecForm) and give it the statement position of its item
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// parseExecItem parses exec_decl (parseExecForm) and, for a parsed statement,
// sets its Col, EndLine and EndCol from the item (stmtPos).
func parseExecItem(it item, path string) (ast.Exec, bool, error) {
	exec, ok, err := parseExecForm(it, path)
	if ok && err == nil {
		exec.Col, exec.EndLine, exec.EndCol = stmtPos(it)
	}
	return exec, ok, err
}
