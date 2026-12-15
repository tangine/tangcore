//ff:func feature=tango type=parser control=sequence
//ff:what parseInternalHeadKo — parse an internal trigger head (발생 시 event / 매 ~마다 tick)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseInternalHeadKo parses the tango:내부 trigger head: "<이벤트> 발생 시" (OnEvent;
// the event expression is stored verbatim like EN `on <event>` — eventTextKo) or "매 <interval>마다[, `C` 까지]" (EveryTick,
// parseEveryClauseKo normalizes the interval and reads the until case). It returns
// an ast.Internal with no body — the caller walks the run/check children.
func parseInternalHeadKo(it scan.Item, path string) (ast.Internal, error) {
	if body, ok := takeSuffixKo(it.Text, "발생 시"); ok {
		event, ok := eventTextKo(body)
		if !ok {
			return ast.Internal{}, errAtKo(path, it.No, diag.CodeSyntax, "expected an event (`이름`, `별칭`.`이름`, `별칭`.name, or name) before '발생 시', got %q", body)
		}
		in := ast.Internal{Kind: ast.OnEvent, Event: event}
		in.Line, in.Col, in.EndLine, in.EndCol = stmtPosKo(it)
		return in, nil
	}
	rest, ok := takeKeywordKo(it.Text, "매")
	if !ok {
		return ast.Internal{}, errAtKo(path, it.No, diag.CodeUnknownStatement, "expected '`이벤트` 발생 시' or '매 <간격>마다', got %q", it.Text)
	}
	interval, until, err := parseEveryClauseKo(rest, it.No, path)
	if err != nil {
		return ast.Internal{}, err
	}
	in := ast.Internal{Kind: ast.EveryTick, Interval: interval, Until: until}
	in.Line, in.Col, in.EndLine, in.EndCol = stmtPosKo(it)
	return in, nil
}
