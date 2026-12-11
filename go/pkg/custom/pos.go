//ff:type feature=custom type=model
//ff:what Pos — 원문 안의 위치(파일, 1부터 세는 줄·바이트 열, 0은 모름)
package custom

// Pos is a location in a checked file or folder. Line and Col are
// 1-based and Col counts bytes, as go/token does; 0 means unknown (a
// whole-file or folder problem has Line 0, a line-only one Col 0).
type Pos struct {
	File string
	Line int
	Col  int
}
