//ff:func feature=custom type=util control=sequence
//ff:what isManifestDir — 폴더에 manifest.yaml 일반 파일이 있는지(yongol specs 폴더)
package custom

import (
	"os"
	"path/filepath"
)

// isManifestDir reports whether dir holds a regular file manifest.yaml:
// a yongol specs folder.
func isManifestDir(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, manifestFile))
	return err == nil && fi.Mode().IsRegular()
}
