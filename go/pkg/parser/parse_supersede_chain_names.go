//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseSupersedeChainNames — parse "`A` > `B` > ..." into at least 3 distinct names
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseSupersedeChainNames reads backtick-quoted names separated by '>' until
// the text is exhausted. A missing name, a duplicate name, a separator other
// than '>', or fewer than 3 names is an error at at's line. spans holds the
// span of each name, backticks included.
func parseSupersedeChainNames(s, path string, at textAt) ([]string, []ast.Span, error) {
	var names []string
	var spans []ast.Span
	seen := map[string]bool{}
	rest := strings.TrimSpace(s)
	for {
		name, tail, span, ok := takeBacktickAt(rest, at)
		if !ok {
			return nil, nil, errAt(path, at.line, diag.CodeSyntax, "expected backtick-quoted name in supersede chain")
		}
		if seen[name] {
			return nil, nil, errAt(path, at.line, diag.CodeSupersedeChain, "duplicate name %q in supersede chain", name)
		}
		seen[name] = true
		names = append(names, name)
		spans = append(spans, span)
		rest = strings.TrimSpace(tail)
		if rest == "" {
			break
		}
		if !strings.HasPrefix(rest, ">") {
			return nil, nil, errAt(path, at.line, diag.CodeSyntax, "expected '>' in supersede chain, got %q", rest)
		}
		rest = strings.TrimSpace(rest[1:])
	}
	if len(names) < 3 {
		return nil, nil, errAt(path, at.line, diag.CodeSupersedeChain, "supersede chain requires at least 3 names")
	}
	return names, spans, nil
}
