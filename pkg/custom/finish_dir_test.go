//ff:func feature=custom type=test control=sequence
//ff:what finishDir — .go가 있으면 패키지를 앞에, 하위 폴더도 .go도 없는 폴더는 TSV-002, internal 자체와 중간 폴더는 진단 없음
package custom

import (
	"path/filepath"
	"testing"
)

func TestFinishDir(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.go": "package pay\n"})
	sub := Package{Path: "internal/pay/sub"}
	pkgs, diags := finishDir(&dirScan{t: target{layout: true}, goFiles: []string{filepath.Join(dir, "a.go")}, packages: []Package{sub}}, dir, "pay")
	if len(pkgs) != 2 || pkgs[0].Name != "pay" || pkgs[1].Path != sub.Path || len(diags) != 0 {
		t.Errorf("package: %+v %v", pkgs, diags)
	}
	if pkgs, diags := finishDir(&dirScan{t: target{layout: true}}, dir, "pay"); len(pkgs) != 0 || len(diags) != 1 || diags[0].Code != CodeEmptyPackage || diags[0].File != dir {
		t.Errorf("empty: %v %v", pkgs, diags)
	}
	if pkgs, diags := finishDir(&dirScan{t: target{layout: true}, children: 1, packages: []Package{sub}}, dir, "pay"); len(pkgs) != 1 || len(diags) != 0 {
		t.Errorf("middle: %v %v", pkgs, diags)
	}
	if pkgs, diags := finishDir(&dirScan{t: target{layout: true}}, dir, ""); len(pkgs) != 0 || len(diags) != 0 {
		t.Errorf("internal root: %v %v", pkgs, diags)
	}
}
