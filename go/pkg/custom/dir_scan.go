//ff:type feature=custom type=model
//ff:what dirScan — 폴더 하나를 훑은 결과(이 폴더의 .go 파일, 하위 패키지, 진단, 읽은 하위 폴더 수)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// dirScan collects, for target t, what one folder's entries give: the .go files of the
// folder's own package (not _test.go), the packages of the folders read
// below it, the diagnostics, and how many sub-folders were read (a
// middle folder with sub-folders but no .go file is not empty).
type dirScan struct {
	t        target
	goFiles  []string
	packages []Package
	diags    []diagnostic.Diagnostic
	children int
}
