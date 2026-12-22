//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what parsePackageFiles — locates a Go package from a directory with go/build and parses its non-test files
package gen

import (
	"fmt"
	goast "go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
)

// parsePackageFiles locates importPath as seen from dir (go/build runs the go
// command there, so the module graph of dir's module applies) and parses the
// package's non-test Go files that match the default build context. The
// error says why it could not: the package cannot be located (not found, no
// enclosing module, no buildable Go files, …) or one of its files does not
// parse.
func parsePackageFiles(dir, importPath string) ([]*goast.File, error) {
	ctx := build.Default
	ctx.Dir = dir
	pkg, err := ctx.Import(importPath, "", 0)
	if err != nil {
		return nil, fmt.Errorf("cannot locate Go package %q: %w", importPath, err)
	}
	fset := token.NewFileSet()
	var files []*goast.File
	for _, name := range pkg.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(pkg.Dir, name), nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("the Go package %q does not parse: %w", importPath, err)
		}
		files = append(files, f)
	}
	return files, nil
}
