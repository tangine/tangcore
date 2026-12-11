//ff:func feature=custom type=util control=iteration dimension=1
//ff:what importNames — 파일이 import한 패키지를 부르는 이름들(별칭 또는 경로 끝)
package custom

import (
	"go/ast"
	"path"
	"strconv"
)

// importNames returns the names f calls its imported packages by: the
// alias when written, otherwise the last element of the path, as
// fileQualifiers takes it (a path ending in a major version such as
// yaml.v3 is not its package name, which is not told without go/types).
func importNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, s := range f.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		name := path.Base(p)
		if s.Name != nil {
			name = s.Name.Name
		}
		names[name] = true
	}
	return names
}
