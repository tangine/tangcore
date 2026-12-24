//ff:func feature=custom type=util control=sequence
//ff:what offsetPos — 파일 내용의 바이트 오프셋을 1부터 세는 줄·바이트 열 위치로
package custom

import (
	"bytes"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// offsetPos returns the position of byte offset off of src (file p):
// 1-based line and byte column.
func offsetPos(p string, src []byte, off int) diagnostic.Pos {
	before := src[:off]
	line := bytes.Count(before, []byte("\n")) + 1
	col := off - (bytes.LastIndexByte(before, '\n') + 1) + 1
	return diagnostic.Pos{File: p, Line: line, Col: col}
}
