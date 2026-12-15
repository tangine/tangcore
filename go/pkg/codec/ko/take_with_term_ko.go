//ff:func feature=tango type=parser control=selection
//ff:what takeWithTermKo — consume one term of a 기준 clause: a backtick Definitions term or the '{…}' rule argument block
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// takeWithTermKo consumes one term of a 기준 adnominal clause at the start of s
// (after spaces/tabs): either the rule argument block {name: value, …}
// (parseArgObjectKo; returned as args, term "") or a backtick Definitions term.
// hasBlock reports that the clause already had a block: a second block, and an
// empty top-level block {}, are errors. ok is false — with s returned — when s
// starts with neither, or the backtick name is the alias half of a ref (`a`.`f`).
func takeWithTermKo(s string, hasBlock bool, line int, path string) (term string, args []ast.DoArg, tail string, ok bool, err error) {
	t := strings.TrimLeft(s, " \t")
	switch {
	case strings.HasPrefix(t, "{") && hasBlock:
		return "", nil, s, false, errAtKo(path, line, diag.CodeArgBlock, "a 기준 clause takes at most one {…} rule argument block")
	case strings.HasPrefix(t, "{"):
		args, tail, err = parseArgObjectKo(t, line, 1+len(t), path)
		if err == nil && len(args) == 0 {
			err = errAtKo(path, line, diag.CodeArgBlock, "empty rule argument block {} (omit the block instead)")
		}
		return "", args, tail, err == nil, err
	}
	name, tail, ok := takeBacktick(t)
	if !ok || strings.HasPrefix(tail, ".") {
		return "", nil, s, false, nil
	}
	return name, nil, tail, true, nil
}
