//ff:func feature=custom type=parser control=selection
//ff:what rawEntry.field — FuncEntry 리터럴 필드 하나: Fn은 식 그대로, Usage는 문자열 리터럴만. 키 없는 필드·모르는 필드·리터럴 아닌 Usage는 까닭
package custom

import "go/ast"

// field reads one element of a FuncEntry literal into r: Fn keeps its
// expression, Usage must be a string literal. An element that is not
// keyed by a field name, an unknown field or a Usage that is not a
// string literal gives why the entry cannot be read; "" when it reads.
func (r *rawEntry) field(el ast.Expr) string {
	key, value := fieldOf(el)
	switch key {
	case "Fn":
		r.fn = value
	case "Usage":
		s, ok := stringLit(value)
		if !ok {
			return "has a Usage that is not a string literal"
		}
		r.usage = s
	case "":
		return "is not a keyed FuncEntry literal {Fn: Name, Usage: ...}"
	default:
		return "has the unknown field " + key + "; a FuncEntry has Fn and Usage"
	}
	return ""
}
