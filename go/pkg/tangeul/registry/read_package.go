//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what readPackage — reads every TANGDOWN document of one directory into a tangdownPackage
package registry

import "path/filepath"

// readPackage reads the documents of directory dir (absolute path abs) in
// file name order (documentFiles). A document that cannot be read adds its
// diagnostics to Diags (ReadDocument) and is left out of Docs; a directory
// that cannot be read sets Err.
func readPackage(dir, abs string) *tangdownPackage {
	p := &tangdownPackage{Dir: dir, Abs: abs}
	names, err := documentFiles(abs)
	if err != nil {
		p.Err = err
		return p
	}
	for i, name := range names {
		names[i] = filepath.Join(dir, name)
	}
	return readSources(dir, abs, names)
}
