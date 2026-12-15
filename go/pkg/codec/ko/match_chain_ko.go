//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what matchChainKo — match '`A` > `B` > `C` 순서로 배제한다' and check its names (three or more, no repeat)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// matchChainKo matches a supersede priority chain against chainPatKo and
// desugars it (chainEdgesKo). The chain needs three or more names and may
// not repeat one.
func matchChainKo(toks []tokKo, it scan.Item, path string) ([]ast.Supersede, error) {
	line := it.No
	caps, ok := matchPatternKo(chainPatKo, toks)
	if !ok {
		return nil, errAtKo(path, line, diag.CodeSyntax, "expected '`A` > `B` > `C` 순서로 배제한다', got %q", tokensTextKo(toks))
	}
	var names []string
	seen := map[string]bool{}
	for _, t := range caps["name"] {
		if seen[t.Parts[0]] {
			return nil, errAtKo(path, line, diag.CodeSupersedeChain, "duplicate name %q in supersede chain", t.Parts[0])
		}
		seen[t.Parts[0]] = true
		names = append(names, t.Parts[0])
	}
	if len(names) < 3 {
		return nil, errAtKo(path, line, diag.CodeSupersedeChain, "supersede chain requires at least 3 names")
	}
	return chainEdgesKo(caps["name"], it), nil
}
