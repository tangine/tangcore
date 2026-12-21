//ff:func feature=tangdown type=parser control=sequence
//ff:what parseEveryClauseKo — parse the interval and optional `C` 까지 until clause after 매
package ko

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseEveryClauseKo parses the every-tick clause after 매: the interval (split
// off by splitEveryKo at its 마다, then normalized to the English canonical form
// by normalizeIntervalKo — an unknown unit is an error here, at the line) and an
// optional "`C` 까지" until clause, with or without the separating comma. 까지 is a
// keyword (not a particle).
func parseEveryClauseKo(s string, line int, path string) (interval string, until string, err error) {
	raw, rest := splitEveryKo(s)
	iv, ok := normalizeIntervalKo(raw)
	if !ok {
		return "", "", errAtKo(path, line, diag.CodeSyntax, "unrecognized interval %q (want <수>초, <수>분, <수>시간, or a clock time like 7:00)", raw)
	}
	rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), ","))
	if rest == "" {
		return iv, "", nil
	}
	untilBody, ok := takeSuffixKo(rest, "까지")
	if !ok {
		return "", "", errAtKo(path, line, diag.CodeSyntax, "expected '까지' in until clause, got %q", rest)
	}
	name, tail, ok := takeBacktick(untilBody)
	if !ok {
		return "", "", errAtKo(path, line, diag.CodeSyntax, "expected backtick-quoted case name before '까지'")
	}
	if strings.TrimSpace(skipParticlesKo(tail)) != "" {
		return "", "", errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", tail)
	}
	return iv, name, nil
}
