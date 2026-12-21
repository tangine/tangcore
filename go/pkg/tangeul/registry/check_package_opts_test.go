//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckPackageOpts — the options reach the context read order check; documents come back either way
package registry

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestCheckPackageOpts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "p")
	writeTestFile(t, filepath.Join(dir, "a.md"), "## tangdown:주제\n- 이 문서는 `p` 의 `a` 이다\n\n"+
		"## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n\n"+
		"## tangdown:업무\n- `e` 를 한다면\n  1. {a: 맥락[\"k\"]} 로 `f`.`G` 한다\n")
	count := func(l diag.List) int {
		n := 0
		for _, d := range l {
			if d.Code == diag.CodeContextReadOrder {
				n++
			}
		}
		return n
	}
	docs, diags := checkPackage(dir, PackageOptions{})
	if len(docs) != 1 || count(diags) != 0 {
		t.Fatalf("host unknown: docs=%v diags=%v", docs, diags)
	}
	docs, diags = checkPackage(dir, PackageOptions{HostKeys: []string{"request"}})
	if len(docs) != 1 || count(diags) != 1 {
		t.Fatalf("host keys: docs=%v diags=%v", docs, diags)
	}
	if _, diags = checkPackage(dir, PackageOptions{HostKeys: []string{"k"}}); count(diags) != 0 {
		t.Fatalf("host key k: %v", diags)
	}
}
