//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseCertaintyClause — parse "if THRESHOLD_OP INT % certain"
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// certaintyOps lists the four recognized threshold operators.
var certaintyOps = []string{"at least", "above", "less than", "at most"}

// parseCertaintyClause parses "if <op> <N>% certain".
func parseCertaintyClause(s string, path string, line int) (*ast.Certainty, error) {
	rest, ok := takeKeyword(s, "if")
	if !ok {
		return nil, errAt(path, line, diag.CodeSyntax, "expected 'if' certainty clause, got %q", s)
	}
	var op string
	for _, o := range certaintyOps {
		if r2, ok2 := takeKeyword(rest, o); ok2 {
			op, rest = o, r2
			break
		}
	}
	if op == "" {
		return nil, errAt(path, line, diag.CodeSyntax, "expected certainty operator, got %q", rest)
	}
	rest = trimStart(rest)
	i := 0
	for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
		i++
	}
	if i == 0 {
		return nil, percentMiss(rest, path, line)
	}
	pct, rest, err := atoiRest(rest, i, path, line)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(rest, ".") {
		return nil, errAt(path, line, diag.CodeNumber, "certainty percent must be an integer 0..100, got %q", strings.TrimSpace(s))
	}
	if pct > 100 {
		return nil, errAt(path, line, diag.CodeNumber, "certainty percent %d is out of range 0..100", pct)
	}
	rest, ok = takeKeyword(rest, "%")
	if !ok {
		return nil, errAt(path, line, diag.CodeSyntax, "expected '%%' after percent, got %q", rest)
	}
	rest, ok = takeKeyword(rest, "certain")
	if !ok {
		return nil, errAt(path, line, diag.CodeSyntax, "expected 'certain', got %q", rest)
	}
	if strings.TrimSpace(rest) != "" {
		return nil, errAt(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return &ast.Certainty{Op: op, Percent: pct}, nil
}
