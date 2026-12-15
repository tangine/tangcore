//ff:func feature=cli type=command control=sequence
//ff:what genGeul — generates one .geul document to Go: to stdout without -o, else <name>.go in the output folder
package tangocli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// genGeul is the former `tango gen <file.geul>`, given the document the check
// read from path (checkDocument, so it is not loaded twice): it resolves
// the See aliases naming TANGO packages to Go import paths
// (registry.TangoImports, the one place that resolves See paths) and generates
// the document as a package of one file (helpers inline), with `reads … from`
// definitions materialized through defaultLoaders. A .geul cannot carry an
// alias-qualified checking clause, so no cross-document cycle check is
// needed. Without -o the source goes to stdout, as before. With -o, which is
// now an output folder, it is written to <folder>/<name>.go (the .geul file
// name with .go); a -o ending in .go — the old file-path form — is an error
// that says so, rather than a folder named like a Go file.
func genGeul(cmd *cobra.Command, doc *ast.Document, path, out string) error {
	if strings.HasSuffix(out, ".go") {
		return fmt.Errorf("-o %s: -o is an output folder now; the file is written as <folder>/%s", out, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".go")
	}
	imports, err := registry.TangoImports(doc)
	if err != nil {
		return err
	}
	src, err := gen.GenerateWithOptions(doc, gen.GenerateOptions{Loaders: defaultLoaders(), Imports: imports})
	if err != nil {
		return err
	}
	if out == "" {
		fmt.Fprint(cmd.OutOrStdout(), src)
		return nil
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".go"), []byte(src), 0o644)
}
