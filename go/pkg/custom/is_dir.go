//ff:func feature=custom type=util control=sequence
//ff:what isDir — 경로가 있는 폴더인지
package custom

import "os"

// isDir reports whether path exists and is a folder.
func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
