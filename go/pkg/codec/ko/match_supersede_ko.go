//ff:func feature=tango type=parser control=sequence
//ff:what matchSupersedeKo — match '`X` 면 `Y` 배제한다' against supersedePatKo
package ko

import (
	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/codec/scan"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// matchSupersedeKo matches a supersede edge `X` 면 `Y` 배제한다: X (before the
// 면/이면 condition marker) supersedes Y.
func matchSupersedeKo(toks []tokKo, it scan.Item, path string) (ast.Supersede, error) {
	caps, ok := matchPatternKo(supersedePatKo, toks)
	if !ok {
		return ast.Supersede{}, errAtKo(path, it.No, diag.CodeSyntax, "expected '`X` 면 `Y` 배제한다', got %q", tokensTextKo(toks))
	}
	return supersedeAtKo(caps["superseder"][0], caps["superseded"][0], it), nil
}
