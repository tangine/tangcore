//ff:func feature=custom type=rule control=selection
//ff:what pkgBuilder.entryKind — Funcs 항목의 Fn이 키와 같은 이름의 이 패키지 공개 rule·do 함수면 그 종류, 아니면 까닭(Fn 없음·이름 아님·키 불일치·없는 함수·비공개·꼴 아님)
package custom

import (
	"go/ast"

	"github.com/toulminhq/tangocore/go/internal/check"
)

// entryKind gives the kind of the Funcs entry keyed name whose Fn is fn.
// Fn must be the bare name of an exported package function of this
// package (not a _test.go file) equal to the key, with a rule or do
// signature (hostShape). Otherwise the kind is "" and the second result
// says why, to follow "Funcs entry <name>" in a TSV-008 message.
func (b *pkgBuilder) entryKind(name string, fn ast.Expr) (Kind, string) {
	id, _ := fn.(*ast.Ident)
	var top topFunc
	declared := false
	if id != nil {
		top, declared = b.fns[id.Name]
	}
	switch {
	case fn == nil:
		return "", "has no Fn"
	case id == nil:
		return "", "has an Fn that is not the name of a function of this package"
	case contract(check.CheckingInvalidhostkey, map[string]any{"key": name, "function": id.Name}):
		return "", "has Fn " + id.Name + "; the key must be the function name"
	case !declared:
		return "", "has Fn " + id.Name + ", which is not a function declared in this package"
	case !ast.IsExported(id.Name):
		return "", "has Fn " + id.Name + ", which is not exported"
	case top.kind == "":
		return "", "has Fn " + id.Name + ", which " + top.reason
	default:
		return top.kind, ""
	}
}
