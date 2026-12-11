//ff:func feature=tango type=util control=sequence
//ff:what isDocumentFile — whether a directory entry is a TANGO document: a .geul, or a .md with a `## tango:` section header
package registry

import (
	"os"
	"path/filepath"
)

// isDocumentFile reports whether the entry e of directory dir is a TANGO
// document (if-else, one level): a subdirectory is not; a .geul file is; a .md
// file is when its text has a `## tango:` section header (tangoHeaderLocale),
// so a README.md beside the documents is not; any other file is not. The
// error is the .md file's read error.
func isDocumentFile(dir string, e os.DirEntry) (bool, error) {
	ext := filepath.Ext(e.Name())
	if e.IsDir() || (ext != ".geul" && ext != ".md") {
		return false, nil
	}
	if ext == ".geul" {
		return true, nil
	}
	src, err := os.ReadFile(filepath.Join(dir, e.Name()))
	if err != nil {
		return false, err
	}
	return tangoHeaderLocale(src) != "", nil
}
