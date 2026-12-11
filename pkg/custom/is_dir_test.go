//ff:func feature=custom type=test control=sequence
//ff:what isDir — 폴더는 참, 파일과 없는 경로는 거짓
package custom

import (
	"path/filepath"
	"testing"
)

func TestIsDir(t *testing.T) {
	dir := writeTree(t, map[string]string{"f.txt": "x"})
	if !isDir(dir) || isDir(filepath.Join(dir, "f.txt")) || isDir(filepath.Join(dir, "none")) {
		t.Error("isDir wrong")
	}
}
