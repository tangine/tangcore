//ff:type feature=custom type=model
//ff:what Field — 구조체 필드 하나(이름·타입 원문·태그·위치)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Field is one struct field. "A, B int" gives two fields. Name is "" for
// an embedded field. Type is the source text of the type expression as
// written (no go/types: "time.Time", "[]*Item", "map[string]any"). Tag is
// the tag string without its quotes (json:"id"), "" when absent. Pos is
// the field name, or the type of an embedded field.
type Field struct {
	Name string
	Type string
	Tag  string
	Pos  diagnostic.Pos
}
