//ff:func feature=custom type=test-helper control=sequence
//ff:what litValue — 시험용: 리터럴 노드의 원문 값(노드가 아니면 빈 문자열)
package custom

import "go/ast"

// litValue returns lit.Value when ok, "" otherwise.
func litValue(lit *ast.BasicLit, ok bool) string {
	if !ok {
		return ""
	}
	return lit.Value
}
