//ff:func feature=tango type=parser control=sequence
//ff:what parseConstValue — split a ConstDef's literal value from its "as Ref" clause
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseConstValue splits "<literal> [as <Ref>]" into its literal value and an
// optional spec Ref. The literal is read by parseLiteral (a quoted string
// alone, or an unquoted value without backticks or control characters).
func parseConstValue(s string, path string, at textAt) (string, *ast.Ref, error) {
	idx := strings.Index(s, " as `")
	if idx < 0 {
		value, err := parseLiteral(strings.TrimSpace(s), path, at.line)
		return value, nil, err
	}
	value, err := parseLiteral(strings.TrimSpace(s[:idx]), path, at.line)
	if err != nil {
		return "", nil, err
	}
	refPart := strings.TrimSpace(s[idx+len(" as "):])
	ref, rest, ok := parseRefAt(refPart, at)
	if !ok {
		return "", nil, errAt(path, at.line, diag.CodeSyntax, "expected reference after 'as'")
	}
	if strings.TrimSpace(rest) != "" {
		return "", nil, errAt(path, at.line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return value, &ref, nil
}
