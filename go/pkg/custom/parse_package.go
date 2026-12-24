//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what parsePackage — 폴더의 .go 파일을 읽고 파싱해 Package 모델을 만들고 패키지 단독 검사(이름·main·중복·Funcs 레지스트리)를 한다
package custom

import (
	"go/token"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parsePackage reads and parses the .go files of folder dir (rel below
// internal/) and builds its Package: reference path internal/<rel>, the
// files that parsed, and the package rules a pkgBuilder checks file by
// file and then, for var Funcs, over the whole package (finish). Files
// that do not read or parse are reported and add nothing.
func parsePackage(t target, dir, rel string, paths []string) (Package, []diagnostic.Diagnostic) {
	files, diags := parseFiles(token.NewFileSet(), paths)
	b := &pkgBuilder{std: t.std, pkg: Package{Path: t.pkgPath(rel), Dir: dir}, names: map[string]diagnostic.Pos{}, fns: map[string]topFunc{}}
	for _, f := range files {
		b.file(f)
	}
	b.finish()
	b.checkDoHTTPStatus(files)
	return b.pkg, append(diags, b.diags...)
}
