//ff:func feature=custom type=test-helper control=sequence
//ff:what scanCodeUse — 시험용: Go 파일 하나에서 쓰인 식별자를 모으고 코드 꼴 문자열 리터럴을 오류로 낸다
package custom

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// scanCodeUse parses the Go file at path, marks every identifier it uses
// in used and returns an error for each string literal shaped like a
// diagnostic code. A file that does not parse is one error.
func scanCodeUse(fset *token.FileSet, path string, used map[string]bool) []error {
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return []error{err}
	}
	var errs []error
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			used[id.Name] = true
		}
		lit, ok := n.(*ast.BasicLit)
		if s, err := strconv.Unquote(litValue(lit, ok)); ok && lit.Kind == token.STRING && err == nil && codePattern.MatchString(s) {
			errs = append(errs, fmt.Errorf("%s: code literal %q: use the constant generated from codes.yaml", fset.Position(lit.Pos()), s))
		}
		return true
	})
	return errs
}
