//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseCertaintyKo — parse a '확신 N% <문턱>' confidence gate into an ast.Certainty
package ko

import (
	"strconv"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseCertaintyKo parses the confidence gate "확신 <N>% <문턱>" (e.g.
// "확신 75% 이상이면"), producing an ast.Certainty with the integer percent and the
// canonical English threshold operator (certaintyOpKo). The percent must lie in
// [0, 100]. The trailing 문턱 token is a
// compound keyword (이상이면/초과면/미만이면/이하면) whose 면/이면 is not a standalone particle.
func parseCertaintyKo(cond string, line int, path string) (*ast.Certainty, error) {
	rest, ok := takeKeywordKo(strings.TrimSpace(cond), "확신")
	if !ok {
		return nil, errAtKo(path, line, diag.CodeSyntax, "expected '확신' in certainty gate, got %q", cond)
	}
	rest = strings.TrimLeft(rest, " \t")
	i := 0
	for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
		i++
	}
	if i == 0 {
		return nil, errAtKo(path, line, diag.CodeNumber, "expected integer percent in certainty gate, got %q", rest)
	}
	pct, err := strconv.Atoi(rest[:i])
	if err != nil {
		return nil, errAtKo(path, line, diag.CodeNumber, "invalid percent %q: %v", rest[:i], err)
	}
	if pct > 100 {
		return nil, errAtKo(path, line, diag.CodeNumber, "certainty percent %d is out of range 0..100", pct)
	}
	rest = strings.TrimLeft(rest[i:], " \t")
	if !strings.HasPrefix(rest, "%") {
		return nil, errAtKo(path, line, diag.CodeSyntax, "expected '%%' after percent, got %q", rest)
	}
	op, ok := certaintyOpKo(strings.TrimSpace(rest[1:]))
	if !ok {
		return nil, errAtKo(path, line, diag.CodeSyntax, "expected certainty threshold operator, got %q", rest[1:])
	}
	return &ast.Certainty{Op: op, Percent: pct}, nil
}
