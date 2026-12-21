//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what checkChains — reject a document whose supersede chain heads are not followed by their expansion
package stream

import "github.com/tangine/tangcore/go/pkg/ast"

// checkChains runs checkCaseChains over every case. The writer encodes a chain
// head as its full pair expansion and the reader rebuilds the head plus that
// expansion, so a head whose following edges differ would load as a different
// AST; such a document is refused before any byte is written.
func checkChains(a *ast.Document) error {
	for ci := range a.Cases {
		if err := checkCaseChains(&a.Cases[ci]); err != nil {
			return err
		}
	}
	return nil
}
