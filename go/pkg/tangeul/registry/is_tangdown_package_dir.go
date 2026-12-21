//ff:func feature=tangdown type=util control=sequence
//ff:what isTangdownPackageDir — decides a See path's kind: a directory holding TANGDOWN documents is a TANGDOWN package, anything else a Go package
package registry

import "os"

// isTangdownPackageDir decides the kind of a See path from the filesystem
// (if-else, one level), given the path resolved against the declaring
// document's directory: when no directory exists there, the path is a Go
// import path (false); a directory holding TANGDOWN documents (documentFiles) is
// a TANGDOWN package (true) — so a local TANGDOWN package wins over a Go package of
// the same path; a directory without any is a Go import path again. A
// directory that exists but cannot be read is reported as a TANGDOWN package with
// the read error, so the package check reports it (TGV-032) instead of
// silently treating it as Go.
func isTangdownPackageDir(dir string) (bool, error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return false, nil
	}
	names, err := documentFiles(dir)
	if err != nil {
		return true, err
	}
	return len(names) > 0, nil
}
