//ff:func feature=tango type=parser control=sequence
//ff:what parseWithTerm — parse one term of a with clause: a backtick-quoted definitions term or a {…} rule argument block
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseWithTerm parses one 'and'-joined term of a with clause at the start of
// s: a json-like argument block {name: value, …} (parseArgObject) or a
// backtick-quoted definitions term. It returns the term name ("" for a block),
// the block's arguments (nil for a term), and the rest. hasArgs reports whether
// the clause already had a block: a second block and an empty block are
// errors, as is anything that is neither form.
func parseWithTerm(s string, hasArgs bool, path string, at textAt) (string, []ast.DoArg, string, error) {
	if r, ok := strings.CutPrefix(trimStart(s), "{"); ok {
		if hasArgs {
			return "", nil, "", errAt(path, at.line, diag.CodeArgBlock, "a with clause takes at most one {…} argument block")
		}
		args, tail, err := parseArgObject(r, at, path)
		if err != nil {
			return "", nil, "", err
		}
		if len(args) == 0 {
			return "", nil, "", errAt(path, at.line, diag.CodeArgBlock, "empty argument block {} is not allowed in a with clause")
		}
		return "", args, tail, nil
	}
	name, tail, ok := takeBacktick(s)
	if !ok {
		return "", nil, "", errAt(path, at.line, diag.CodeSyntax, "expected backtick-quoted term or {…} arguments after 'with'/'and'")
	}
	return name, nil, tail, nil
}
