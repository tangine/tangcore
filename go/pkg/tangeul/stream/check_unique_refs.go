//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what checkUniqueRefs — refuse a Doc in which two statement Blocks point at the same AST element
package stream

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// checkUniqueRefs requires every StmtBlock to carry a distinct StmtRef. Two
// blocks sharing one (a repeated Subject line, for instance) would encode the
// element twice under one Edge Id and produce a .geul file that cannot be
// loaded, so the Writer refuses the Doc instead.
func checkUniqueRefs(d *doc.Doc) error {
	seen := map[string]doc.Span{}
	for _, b := range d.Blocks {
		if b.Kind != doc.StmtBlock {
			continue
		}
		k := tidKey(b.Ref)
		if first, dup := seen[k]; dup {
			return fmt.Errorf("tangeul/stream: source bytes %d and %d are two statements for one AST element (section %d, path %v)", first.Off, b.Span.Off, uint16(b.Ref.Sec), b.Ref.Path)
		}
		seen[k] = b.Span
	}
	return nil
}
