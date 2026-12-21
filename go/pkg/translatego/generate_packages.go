//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what generatePackages — the Go files of every package that holds documents, package by package
package translatego

// generatePackages generates every package of pkgs that holds documents
// (generatePackage), in order; a directory without documents generates
// nothing. The error is the first package's that cannot be generated.
func generatePackages(pkgs []tangdownPackage, opts Options) ([]File, error) {
	var files []File
	for _, p := range pkgs {
		if len(p.Docs) == 0 {
			continue
		}
		fs, err := generatePackage(p, opts)
		if err != nil {
			return nil, err
		}
		files = append(files, fs...)
	}
	return files, nil
}
