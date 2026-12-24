//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.imports — import마다 경로(따옴표 없이)·별칭(없으면 "")·경로 위치를 원문 순으로 기록한다
package custom

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPkgBuilderImports(t *testing.T) {
	b := newBuilder()
	b.imports(mustGoFile(t, "p/a.go", "package p\n\nimport (\n\t\"fmt\"\n\tx \"example.com/m/internal/pay\"\n\t_ \"embed\"\n)\n"))
	want := []Import{
		{Path: "fmt", Pos: diagnostic.Pos{File: "p/a.go", Line: 4, Col: 2}},
		{Name: "x", Path: "example.com/m/internal/pay", Pos: diagnostic.Pos{File: "p/a.go", Line: 5, Col: 4}},
		{Name: "_", Path: "embed", Pos: diagnostic.Pos{File: "p/a.go", Line: 6, Col: 4}},
	}
	if len(b.pkg.Imports) != 3 || b.pkg.Imports[0] != want[0] || b.pkg.Imports[1] != want[1] || b.pkg.Imports[2] != want[2] {
		t.Errorf("imports = %+v", b.pkg.Imports)
	}
}
