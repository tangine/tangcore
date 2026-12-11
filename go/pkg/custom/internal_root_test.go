//ff:func feature=custom type=test control=sequence
//ff:what internalRoot — manifest.yaml 파일이 있는 폴더는 specs 폴더(PATH/internal, 배치 규칙), specs 폴더의 internal은 그대로 배치 규칙, 폴더인 manifest.yaml이나 그 밖은 PATH 자체(배치 규칙 없음)
package custom

import (
	"path/filepath"
	"testing"
)

func TestInternalRoot(t *testing.T) {
	specs := writeTree(t, map[string]string{"manifest.yaml": "", "internal/": ""})
	if root, s, l := internalRoot(specs); root != filepath.Join(specs, "internal") || !s || !l {
		t.Errorf("specs: %s %v %v", root, s, l)
	}
	in := filepath.Join(specs, "internal")
	if root, s, l := internalRoot(in); root != in || s || !l {
		t.Errorf("specs internal: %s %v %v", root, s, l)
	}
	odd := writeTree(t, map[string]string{"manifest.yaml/": ""})
	if root, s, l := internalRoot(odd); root != odd || s || l {
		t.Errorf("manifest.yaml folder: %s %v %v", root, s, l)
	}
	plain := filepath.Join(t.TempDir(), "internal")
	if root, s, l := internalRoot(plain); root != plain || s || l {
		t.Errorf("plain internal: %s %v %v", root, s, l)
	}
}
