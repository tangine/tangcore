//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what documentFiles — the TANGDOWN document file names of a directory, sorted, an encoded .geul beside its .md dropped
package registry

import "os"

// documentFiles lists the TANGDOWN documents of directory dir (isDocumentFile)
// by file name in sorted order, without the .geul encodings of listed .md
// sources (dropEncoded). The error is the directory's or a .md file's read
// error.
func documentFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		ok, err := isDocumentFile(dir, e)
		if err != nil {
			return nil, err
		}
		if ok {
			names = append(names, e.Name())
		}
	}
	return dropEncoded(names), nil
}
