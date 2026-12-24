//ff:type feature=custom type=model
//ff:what Struct — 패키지 수준 구조체 타입 하나(이름·위치·필드)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Struct is one package-level struct type (type X struct{...}), exported
// or not, in source order. How a host function names its input and
// result structs is not decided yet, so every struct is kept for the
// cross checks. Pos is the type name.
type Struct struct {
	Name   string
	Pos    diagnostic.Pos
	Fields []Field
}
