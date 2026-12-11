//go:build fakecodec

//ff:func feature=cli type=command control=sequence
//ff:what fakeEncodeCodec.RenderStmt — unused stub; runEncode never renders statement text
package tangocli

import "github.com/toulminhq/tango/go/pkg/tangeul/doc"

// RenderStmt is unused by runEncode and always returns an empty statement and
// nil error.
func (f *fakeEncodeCodec) RenderStmt(d *doc.Doc, ref doc.StmtRef) (string, error) {
	return "", nil
}
