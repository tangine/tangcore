//ff:func feature=tango type=parser control=selection
//ff:what parseDoOutputKo — parse a do statement's output tail '해서 {이름: 맥락["k"], …} 에' (쓴다 already consumed)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoOutputKo parses what follows the function ref of a do statement that
// ends in 쓴다: 해서 (attached to the ref or spaced), the output block
// {name: 맥락["k"], …} (parseDoOutputBlockKo), and 에 (attached to '}' or
// spaced) — nothing may follow 에. All parts are required. The retired form
// '해서 맥락["k"] 에 이름 을 쓴다' is an error pointing to the block form.
func parseDoOutputKo(tail string, line int, path string) ([]ast.DoOutput, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(tail, " \t"), "해서")
	rest = strings.TrimLeft(rest, " \t")
	switch {
	case !ok:
		return nil, errAtKo(path, line, diag.CodeArgBlock, "expected 해서 {이름: 맥락[\"키\"]} 에 before 쓴다, got %q", tail)
	case strings.HasPrefix(rest, "맥락"):
		return nil, errAtKo(path, line, diag.CodeRemovedForm, "the output form '해서 맥락[\"키\"] 에 이름 을 쓴다' is no longer accepted; write '해서 {이름: 맥락[\"키\"]} 에 쓴다', got %q", tail)
	case !strings.HasPrefix(rest, "{"):
		return nil, errAtKo(path, line, diag.CodeArgBlock, "expected an output block {이름: 맥락[\"키\"], …} after 해서, got %q", rest)
	}
	outs, rest, err := parseDoOutputBlockKo(rest, line, 1+len(rest), path)
	if err != nil {
		return nil, err
	}
	if r, ok := strings.CutPrefix(strings.TrimLeft(rest, " \t"), "에"); !ok || strings.TrimSpace(r) != "" {
		return nil, errAtKo(path, line, diag.CodeArgBlock, "expected 에 쓴다 after the output block, got %q", rest)
	}
	return outs, nil
}
