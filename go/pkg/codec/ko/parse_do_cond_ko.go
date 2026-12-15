//ff:func feature=tango type=parser control=selection
//ff:what parseDoCondKo — parse a do statement's condition text (a bare 면, a negated 아니면, or a 확신 gate)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoCondKo parses the condition text between the condition name and the
// rest of a do statement: a 확신 gate (parseCertaintyKo) yields its Certainty,
// 이/가 아니면 yields unless=true (a negated condition), particles only (the bare
// 면/이면) yield neither, and anything else is an error.
func parseDoCondKo(condText string, line int, path string) (*ast.Certainty, bool, error) {
	rest := strings.TrimSpace(skipParticlesKo(condText))
	switch {
	case strings.Contains(condText, "확신"):
		cert, err := parseCertaintyKo(condText, line, path)
		return cert, false, err
	case rest == "아니면":
		return nil, true, nil
	case rest != "":
		return nil, false, errAtKo(path, line, diag.CodeTrailingText, "unexpected condition text in do statement: %q", condText)
	default:
		return nil, false, nil
	}
}
