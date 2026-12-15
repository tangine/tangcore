//ff:func feature=tango type=parser control=sequence
//ff:what parseEveryClause — parse an "<interval> [until `case`]" clause
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseEveryClause parses the interval and optional "until `case`" clause
// following "every". An interval without the shape of one (isIntervalToken —
// as KO's `매 …마다`) is a syntax error; its duration is Validate's (TGV-012).
func parseEveryClause(s string, path string, line int) (string, string, error) {
	idx := strings.Index(s, " until ")
	if idx < 0 {
		interval := strings.TrimSpace(s)
		if !isIntervalToken(interval) {
			return "", "", errAt(path, line, diag.CodeSyntax, "expected an interval (<n>s, <n>m, <n>h, or a clock time like 7:00) after 'every', got %q", interval)
		}
		return interval, "", nil
	}
	interval := strings.TrimSpace(s[:idx])
	if !isIntervalToken(interval) {
		return "", "", errAt(path, line, diag.CodeSyntax, "expected an interval (<n>s, <n>m, <n>h, or a clock time like 7:00) after 'every', got %q", interval)
	}
	rest := strings.TrimSpace(s[idx+len(" until "):])
	caseName, rest, ok := takeBacktick(rest)
	if !ok {
		return "", "", errAt(path, line, diag.CodeSyntax, "expected backtick-quoted case name after 'until'")
	}
	if strings.TrimSpace(rest) != "" {
		return "", "", errAt(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return interval, caseName, nil
}
