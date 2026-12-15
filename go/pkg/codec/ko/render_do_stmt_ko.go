//ff:func feature=tango type=parser control=sequence
//ff:what renderDoStmtKo — render a do edge as '[`X` 면] [한 번만] [{이름: 값, …} 로] `F` (한다 | 해서 {이름: 맥락["k"], …} 에 쓴다)'
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderDoStmtKo renders a do edge as a do statement: its condition clause
// (doCondKo — none for an unconditional do), 한 번만 right after it, the argument block
// (renderDoArgsKo) followed by 로, the function ref, then 한다 — or, with
// outputs, 해서 {name: 맥락["k"], …} 에 쓴다 (renderDoOutputsKo). Particles are
// spaced (the canonical spacing of §조사 정책). It inverts parseDoExecKo.
func renderDoStmtKo(e ast.Exec) (string, error) {
	cond, err := doCondKo(e)
	if err != nil {
		return "", err
	}
	var parts []string
	if cond != "" {
		parts = append(parts, cond)
	}
	if e.Once {
		parts = append(parts, "한 번만")
	}
	if len(e.Args) > 0 {
		block, err := renderDoArgsKo(e.Args)
		if err != nil {
			return "", err
		}
		parts = append(parts, block, "로")
	}
	parts = append(parts, renderRefKo(*e.Func))
	if len(e.Outputs) == 0 {
		return strings.Join(append(parts, "한다"), " "), nil
	}
	block, err := renderDoOutputsKo(e.Outputs)
	if err != nil {
		return "", err
	}
	return strings.Join(append(parts, "해서", block, "에 쓴다"), " "), nil
}
