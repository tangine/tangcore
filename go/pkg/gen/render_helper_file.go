//ff:func feature=tangdown type=codegen control=sequence
//ff:what renderHelperFile — the formatted Go file of a package's shared tangdown* helpers, written once per package
package gen

import (
	"fmt"
	"strings"
)

// renderHelperFile returns the formatted Go file, in package pkg, that holds
// the shared tangdown* helpers (writeSharedHelpers) every document file of a
// package may call — f is the union of what the package's documents need
// (packageHelperFlags) — with the imports those helpers use (helperImports).
// The error is go/format's, for a package clause that is not Go.
func renderHelperFile(pkg string, f genFlags) (string, error) {
	var out strings.Builder
	writeHeader(&out, pkg)
	writeImportBlock(&out, helperImports(f))
	fmt.Fprintln(&out)
	writeSharedHelpers(&out, f)
	return formatSource(out.String())
}
