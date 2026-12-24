//ff:func feature=custom type=parser control=selection
//ff:what finishDir — 훑은 폴더를 마무리한다: .go가 있으면 그 패키지를 하위 패키지 앞에, specs 배치에서 .go도 읽은 하위 폴더도 없는 폴더(internal 자체 빼고)는 TSV-002
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// finishDir closes the scan s of folder dir. A folder with .go files is a
// package (parsePackage), placed before the packages below it. In the specs
// layout internal/ itself is never a package, and a folder below it with
// no .go file and no sub-folder read is neither a package nor a middle
// folder (TSV-002); outside it such folders are not judged.
func finishDir(s *dirScan, dir, rel string) ([]Package, []diagnostic.Diagnostic) {
	switch {
	case len(s.goFiles) > 0:
		pkg, diags := parsePackage(s.t, dir, rel, s.goFiles)
		return append([]Package{pkg}, s.packages...), append(s.diags, diags...)
	case s.t.layout && rel != "" && s.children == 0:
		return s.packages, append(s.diags, newDiagnostic(diagnostic.Pos{File: dir}, CodeEmptyPackage, "folder internal/"+rel+" has no .go file and no package folder inside it"))
	default:
		return s.packages, s.diags
	}
}
