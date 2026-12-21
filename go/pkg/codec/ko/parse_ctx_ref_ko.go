//ff:func feature=tangdown type=parser control=selection
//ff:what parseCtxRefKo — parse a ctx reference '맥락["키"]' or '맥락["키"]["키"]' (at most two levels)
package ko

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseCtxRefKo parses a ctx reference at the start of s (after spaces/tabs): the
// word 맥락, one index ["key"] (takeCtxIndexKo), and an optional second index
// ["sub"]. A third level, an empty key at either level, and a malformed index
// are errors. It returns the key, the second-level key ("" when absent), and the
// text after the last ']'.
func parseCtxRefKo(s string, line int, path string) (string, string, string, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(s, " \t"), "맥락")
	key, rest, ok2 := takeCtxIndexKo(rest)
	if !ok || !ok2 {
		return "", "", "", errAtKo(path, line, diag.CodeArgBlock, "expected 맥락[\"키\"] reference, got %q", s)
	}
	sub, hasSub := "", false
	if strings.HasPrefix(rest, "[") {
		if sub, rest, hasSub = takeCtxIndexKo(rest); !hasSub {
			return "", "", "", errAtKo(path, line, diag.CodeArgBlock, "expected 맥락[\"키\"][\"키\"] reference, got %q", s)
		}
	}
	switch {
	case key == "" || (hasSub && sub == ""):
		return "", "", "", errAtKo(path, line, diag.CodeArgBlock, "empty ctx key in %q is not allowed", s)
	case strings.HasPrefix(rest, "["):
		return "", "", "", errAtKo(path, line, diag.CodeArgBlock, "ctx path %q is deeper than two levels, which is not supported", s)
	}
	return key, sub, rest, nil
}
