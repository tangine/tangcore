//ff:func feature=cli type=command control=sequence
//ff:what stubEncodeCodec.RenderStmt — delegates to the wrapped codec (unused by runEncodeWith)
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/tangeul/doc"

// RenderStmt delegates to the wrapped codec.
func (s *stubEncodeCodec) RenderStmt(d *doc.Doc, ref doc.StmtRef) (string, error) {
	return s.inner.RenderStmt(d, ref)
}
