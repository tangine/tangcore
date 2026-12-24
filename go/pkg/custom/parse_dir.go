//ff:func feature=custom type=parser control=sequence
//ff:what ParseDir — Go host 함수 코드(specs 폴더의 internal/, 패키지 폴더 하나 또는 그 아래 트리)를 패키지 모델과 진단으로 바꾼다. tangstd 모듈이면 DB 규칙, 아니면 I/O 규칙
package custom

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseDir parses and checks the Go code of the host functions (rule and
// do) under path.
//
// path is a yongol specs folder (it holds manifest.yaml, the one
// reserved name, and stands for its internal/ folder; without internal/
// there is no user code: no packages, no diagnostics), that internal
// folder, or any other folder: one package folder or a tree of them,
// read recursively. In the specs folder and its internal folder the
// layout is strict: a .go file directly in internal/ (TSP-003), a file
// that is neither .go nor .md (TSP-004) and a folder without a package
// (TSV-002) are reported, and a package's Path is internal/<folder>.
// Elsewhere the root may be a package, other files are not looked at,
// and Path is the import path from the nearest go.mod (else the slash
// path below path).
//
// Everywhere a name starting with _ (TSP-005) and a folder name that is
// not an import path element (TSP-006) are reported and not read, and
// hidden entries, .md notes, _test.go files and testdata/ folders are
// ignored. Every package gets the function contract rules (TSV-001 …
// TSV-010). Outside the specs layout, standard modules enforce the
// database boundary (TSV-012 imports,
// TSV-013 interface.yaml contracts) instead of the custom no-I/O rule
// (TSV-011). Packages come in path order (a folder before the folders
// inside it); diagnostics are sorted by position.
func ParseDir(path string) ([]Package, []diagnostic.Diagnostic) {
	root, t, ok := newTarget(path)
	if !ok {
		return nil, nil
	}
	pkgs, diags := readPackageDir(t, root, "")
	ctx := tangine.NewContext()
	ctx.Set("standard", t.std)
	if score, _ := check.CheckingStandardlibrary(ctx, nil); score > 0 {
		diags = append(diags, dbImportDiags(pkgs)...)
	}
	return pkgs, sortDiagnostics(diags)
}
