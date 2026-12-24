//ff:func feature=custom type=util control=sequence
//ff:what goFile.pos — AST 위치를 진단 위치(파일·줄·바이트 열)로. go/token 열은 이미 바이트라 그대로
package custom

import (
	"go/token"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// pos converts p to a diagnostic position. go/token columns already
// count bytes from the start of the line, the unit of diagnostic.Pos, so
// no ByteCol conversion is needed.
func (f goFile) pos(p token.Pos) diagnostic.Pos {
	at := f.fset.Position(p)
	return diagnostic.Pos{File: f.path, Line: at.Line, Col: at.Column}
}
