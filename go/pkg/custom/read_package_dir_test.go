//ff:func feature=custom type=test control=sequence
//ff:what readPackageDir — 폴더의 패키지를 하위 패키지 앞에 두고, 못 읽는 폴더는 TSP-001
package custom

import (
	"path/filepath"
	"testing"
)

func TestReadPackageDir(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"a.go":     "package pay\n",
		"sub/b.go": "package sub\n",
	})
	pkgs, diags := readPackageDir(target{layout: true}, dir, "pay")
	if len(pkgs) != 2 || pkgs[0].Path != "internal/pay" || pkgs[1].Path != "internal/pay/sub" || len(diags) != 0 {
		t.Errorf("pkgs %+v diags %v", pkgs, diags)
	}
	missing := filepath.Join(dir, "none")
	if p, d := readPackageDir(target{layout: true}, missing, "none"); p != nil || len(d) != 1 || d[0].Code != CodeRead || d[0].File != missing {
		t.Errorf("missing: %v %v", p, d)
	}
}
