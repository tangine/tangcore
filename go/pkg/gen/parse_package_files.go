//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what parsePackageFiles — locates a Go package from a directory with go list and parses its non-test files
package gen

import (
	"context"
	"encoding/json"
	"fmt"
	goast "go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// parsePackageFiles locates importPath as seen from dir (go list runs the go
// command there, so the module graph of dir's module applies) and parses the
// package's non-test Go files that match the default build context. The
// error says why it could not: the package cannot be located (not found, no
// enclosing module, no buildable Go files, …) or one of its files does not
// parse.
func parsePackageFiles(dir, importPath string) ([]*goast.File, error) {
	// Tangdown projects can use a local go.work to expose custom functions.
	// Never fetch packages or execute a project-selected toolchain here.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "list", "-find", "-mod=readonly", "-json=Dir,GoFiles", "--", importPath)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Env = append(cmd.Environ(), "GOPROXY=off", "GONOPROXY=none", "GOVCS=*:off", "GOFLAGS=", "GOTOOLCHAIN="+runtime.Version())
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("cannot locate Go package %q: %w", importPath, ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("cannot locate Go package %q: %w", importPath, err)
	}
	var pkg struct {
		Dir     string
		GoFiles []string
	}
	if err := json.Unmarshal(data, &pkg); err != nil || len(pkg.GoFiles) == 0 || pkg.Dir == "" {
		return nil, fmt.Errorf("cannot locate Go package %q: no buildable Go files", importPath)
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
