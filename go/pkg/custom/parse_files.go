//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what parseFiles — .go 파일들을 읽어(못 읽으면 TSP-001) 파싱한다(문법 오류는 TSP-002). 파싱된 파일만 돌려준다
package custom

import (
	"go/token"
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseFiles reads and parses each of paths, all in fset. A file that
// cannot be read is TSP-001; a file with syntax errors gives its errors
// (TSP-002) and is left out. The files that parsed come in paths order.
func parseFiles(fset *token.FileSet, paths []string) ([]goFile, []diagnostic.Diagnostic) {
	var files []goFile
	var diags []diagnostic.Diagnostic
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			diags = append(diags, newDiagnostic(diagnostic.Pos{File: p}, CodeRead, err.Error()))
			continue
		}
		f, errs := parseGoFile(fset, p, src)
		diags = append(diags, errs...)
		if f != nil {
			files = append(files, goFile{path: p, src: src, ast: f, fset: fset})
		}
	}
	return files, diags
}
