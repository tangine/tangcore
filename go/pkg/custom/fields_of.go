//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what fieldsOf — 구조체 필드 선언 하나를 Field로(이름마다 하나, 임베드는 이름 없이 하나). 타입은 원문, 태그는 따옴표를 벗긴 값
package custom

import (
	"go/ast"
	"strconv"
)

// fieldsOf turns one field declaration into Fields: one per name ("A, B
// int" gives two), or one without a name for an embedded field,
// positioned at its type. Type is the source text; Tag is the tag
// literal unquoted ("" when absent; a literal that parsed always
// unquotes).
func fieldsOf(f goFile, fld *ast.Field) []Field {
	typ, tag := f.text(fld.Type), ""
	if fld.Tag != nil {
		tag, _ = strconv.Unquote(fld.Tag.Value)
	}
	if len(fld.Names) == 0 {
		return []Field{{Type: typ, Tag: tag, Pos: f.pos(fld.Type.Pos())}}
	}
	out := make([]Field, 0, len(fld.Names))
	for _, id := range fld.Names {
		out = append(out, Field{Name: id.Name, Type: typ, Tag: tag, Pos: f.pos(id.Pos())})
	}
	return out
}
