//ff:func feature=custom type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예(go ok 블록, 경로는 internal 아래)를 한 internal 폴더에 써서 ParseDir 하면 진단 없이 패키지와 host 함수가 나온다
package custom

import (
	"testing"
)

func TestGrammar(t *testing.T) {
	blocks := okBlocks(Grammar)
	files := map[string]string{}
	for _, b := range blocks {
		if b[0] == "" {
			t.Fatalf("ok block without a path:\n%s", b[1])
		}
		files[b[0]] = b[1]
	}
	if len(files) == 0 {
		t.Fatal("GRAMMAR.md has no ok block")
	}
	pkgs, diags := ParseDir(writeExample(t, files))
	if len(pkgs) != len(files) || len(diags) != 0 {
		t.Errorf("%d packages for %d blocks, diagnostics %v", len(pkgs), len(files), diags)
	}
}
