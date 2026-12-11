//ff:func feature=custom type=util control=iteration dimension=1
//ff:what findModule — 폴더에서 위로 올라가며 가장 가까운 go.mod를 찾아 module 경로와 그 폴더를 돌려준다(없으면 빈 문자열)
package custom

import (
	"os"
	"path/filepath"
)

// findModule walks up from the absolute folder dir to the nearest go.mod
// and returns its module path (moduleLine) and folder. Without one, or
// when it declares no module, both are "".
func findModule(dir string) (module, modDir string) {
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			return moduleLine(data), dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}
