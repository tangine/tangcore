//ff:func feature=tangdown type=parser control=selection
//ff:what parseCtxRef — parse a ctx reference 'ctx["key"]' or 'ctx["key"]["sub"]' (at most two levels)
package parser

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseCtxRef parses a ctx reference at the start of s (after spaces/tabs): the
// word ctx, one index ["key"] (takeCtxIndex), and an optional second index
// ["sub"]. A third level, an empty key at either level, and a malformed index
// are errors. It returns the key, the second-level key ("" when absent), and the
// text after the last ']'.
func parseCtxRef(s string, line int, path string) (string, string, string, error) {
	rest, ok := strings.CutPrefix(trimStart(s), "ctx")
	key, rest, ok2 := takeCtxIndex(rest)
	if !ok || !ok2 {
		return "", "", "", errAt(path, line, diag.CodeArgBlock, "expected ctx[\"key\"] reference, got %q", s)
	}
	sub, hasSub := "", false
	if strings.HasPrefix(rest, "[") {
		if sub, rest, hasSub = takeCtxIndex(rest); !hasSub {
			return "", "", "", errAt(path, line, diag.CodeArgBlock, "expected ctx[\"key\"][\"key\"] reference, got %q", s)
		}
	}
	switch {
	case key == "" || (hasSub && sub == ""):
		return "", "", "", errAt(path, line, diag.CodeArgBlock, "empty ctx key in %q is not allowed", s)
	case strings.HasPrefix(rest, "["):
		return "", "", "", errAt(path, line, diag.CodeArgBlock, "ctx path %q is deeper than two levels, which is not supported", s)
	}
	return key, sub, rest, nil
}
