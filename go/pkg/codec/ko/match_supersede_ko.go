//ff:func feature=tangdown type=parser control=sequence
//ff:what matchSupersedeKo — match '`X` 면 `Y` 배제한다' against supersedePatKo
package ko

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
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
