//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.packageClause — 첫 파일이 이름을 정하고, 다른 이름은 TSV-001, main은 TSV-003
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderPackageClause(t *testing.T) {
	b := newBuilder()
	b.packageClause(mustGoFile(t, "p/a.go", "package main\n"))
	b.packageClause(mustGoFile(t, "p/b.go", "package main\n"))
	b.packageClause(mustGoFile(t, "p/c.go", "package other\n"))
	want := []string{"p/a.go:1:9 " + CodePackageMain, "p/b.go:1:9 " + CodePackageMain, "p/c.go:1:9 " + CodePackageName}
	if got := diagCodes("", b.diags); b.pkg.Name != "main" || !slices.Equal(got, want) {
		t.Errorf("name %q diags %v", b.pkg.Name, got)
	}
}
