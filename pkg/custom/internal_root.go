//ff:func feature=custom type=util control=selection
//ff:what internalRoot — PATH가 specs 폴더(manifest.yaml 파일이 있음)면 PATH/internal, specs 폴더의 internal이면 그대로 배치 규칙, 아니면 PATH 자체(배치 규칙 없음)
package custom

import (
	"path/filepath"
)

// internalRoot returns the folder path stands for, whether path is a
// specs folder, and whether the specs/internal layout applies. A folder
// holding a regular file manifest.yaml (the one reserved name, no other
// guess) stands for path/internal; a folder named internal whose parent
// is such a specs folder is that internal folder. Any other path is read
// as it is, without the layout rules.
func internalRoot(path string) (root string, specs, layout bool) {
	switch {
	case isManifestDir(path):
		return filepath.Join(path, internalDir), true, true
	case filepath.Base(filepath.Clean(path)) == internalDir && isManifestDir(filepath.Dir(filepath.Clean(path))):
		return path, false, true
	default:
		return path, false, false
	}
}
