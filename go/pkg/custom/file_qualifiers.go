//ff:func feature=custom type=util control=iteration dimension=1
//ff:what fileQualifiers — 파일 import에서 tangine 패키지의 이름(별칭 또는 경로 끝)을 찾는다
package custom

import (
	"go/ast"
	"path"
	"strconv"
)

// fileQualifiers finds the name f gives the tangine package: the alias
// when written, otherwise the last element of the path (its package
// name).
func fileQualifiers(f *ast.File) qualifiers {
	var q qualifiers
	for _, s := range f.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		name := path.Base(p)
		if s.Name != nil {
			name = s.Name.Name
		}
		q.set(p, name)
	}
	return q
}
