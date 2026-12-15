//ff:func feature=cli type=command control=selection
//ff:what genDiags — the check tango gen runs before generating: the package checks of a directory, a .md's package, or a .geul file
package tangocli

import (
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// genDiags runs the check that gates generation, with the Funcs check: a
// directory gets checkDir (every package under it), a .md file the package
// check of its directory (the package it is generated with — translatego works by
// package), anything else checkDocument (a .geul, the one document the
// former `tango gen <file.geul>` took, returned as doc for generation; another
// extension is its error). doc is nil but for a .geul.
func genDiags(path string, isDir bool) (doc *ast.Document, diags diag.List, err error) {
	switch {
	case isDir:
		return nil, checkDir(path), nil
	case filepath.Ext(path) == ".md":
		docs, ds := registry.CheckPackage(filepath.Dir(path))
		return nil, append(ds, funcsErrs(ds, docs)...), nil
	default:
		return checkDocument(path)
	}
}
