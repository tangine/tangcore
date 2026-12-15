//ff:func feature=tango type=parser control=sequence
//ff:what parseDoExecKo — parse a do statement '[`X` (면 | 가 아니면)] [한 번만] [{이름: 값, …} 로] `F` (한다 | 해서 {이름: 맥락["k"], …} 에 쓴다)'
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoExecKo parses the body of a do statement whose verb (한다, or 쓴다 when
// write is true) was already consumed: an optional condition (doCondSplitKo —
// the name `X` and a bare 면, a negated 이/가 아니면, or a 확신 gate,
// parseDoCondKo; without it the do is unconditional), an optional 한 번만/한번만, an optional
// named argument block `{name: value, …} 로` (parseDoInputsKo), the function
// ref, and — for 쓴다 only — the output tail `해서 {name: 맥락["k"], …} 에`
// (parseDoOutputKo). For 한다 only particles may follow the ref.
func parseDoExecKo(body string, write bool, line int, path string) (ast.Exec, error) {
	node, condText, rest := doCondSplitKo(body)
	var cert *ast.Certainty
	var unless bool
	var err error
	if node != "" {
		if cert, unless, err = parseDoCondKo(condText, line, path); err != nil {
			return ast.Exec{}, err
		}
	}
	rest, once := takeOnceKo(rest)
	var args []ast.DoArg
	if strings.HasPrefix(strings.TrimLeft(rest, " \t"), "{") {
		if args, rest, err = parseDoInputsKo(rest, line, path); err != nil {
			return ast.Exec{}, err
		}
	}
	ref, tail, ok := parseRefKo(rest)
	if !ok {
		return ast.Exec{}, errAtKo(path, line, diag.CodeSyntax, "expected function reference in do statement: %q", rest)
	}
	var outs []ast.DoOutput
	if write {
		if outs, err = parseDoOutputKo(tail, line, path); err != nil {
			return ast.Exec{}, err
		}
	} else if strings.TrimSpace(skipParticlesKo(tail)) != "" {
		return ast.Exec{}, errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", tail)
	}
	return ast.Exec{Kind: ast.DoExec, Func: &ref, Args: args, Outputs: outs, Node: node, Unless: unless, Once: once, Certainty: cert, Line: line}, nil
}
