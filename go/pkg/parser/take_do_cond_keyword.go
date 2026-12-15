//ff:func feature=tango type=parser control=sequence
//ff:what takeDoCondKeyword — consume a do statement's 'when' or 'unless' keyword
package parser

import "github.com/toulminhq/tangocore/go/pkg/diag"

// takeDoCondKeyword consumes the keyword that introduces a do statement's
// condition: "when" (unless=false) or "unless" (unless=true, a negated
// condition). Anything else is an error.
func takeDoCondKeyword(s string, line int, path string) (rest string, unless bool, err error) {
	if rest, ok := takeKeyword(s, "when"); ok {
		return rest, false, nil
	}
	if rest, ok := takeKeyword(s, "unless"); ok {
		return rest, true, nil
	}
	return s, false, errAt(path, line, diag.CodeSyntax, "expected 'when' or 'unless' in do edge")
}
