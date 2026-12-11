//ff:func feature=custom type=util control=iteration dimension=1
//ff:what typeKeys — 매개변수·결과 목록을 쉼표로 이은 타입 열쇠로(이름 여럿이면 그만큼, 목록 없으면 "")
package custom

import (
	"go/ast"
	"slices"
	"strings"
)

// typeKeys joins the typeKey of every entry of fl with commas, once per
// name ("a, b int" counts twice, an unnamed entry once). A missing list
// (no results) is "".
func typeKeys(fl *ast.FieldList, q qualifiers) string {
	if fl == nil {
		return ""
	}
	var keys []string
	for _, fld := range fl.List {
		keys = append(keys, slices.Repeat([]string{typeKey(fld.Type, q)}, max(len(fld.Names), 1))...)
	}
	return strings.Join(keys, ",")
}
