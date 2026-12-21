//ff:func feature=tangdown type=util control=sequence
//ff:what ReadDocument — one document's AST, or its problems as diagnostics: the parse diagnostics, else TGV-032
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// ReadDocument reads the one document file at path (loadDocument): a .geul
// through tangeul.Load (its tiling gate included), any other file as TANGDOWN
// markdown parsed in the locale of its `## tangdown:` headers. A document that
// cannot be read yields no AST but diagnostics: the parse diagnostics the
// error carries (TGP, positioned), or else one TGV-032 at path naming the
// error (an unreadable file, a broken .geul stream). The package check reads
// each document with it; `tangdown check md <file>` reads its single file with it.
func ReadDocument(path string) (*ast.Document, diag.List) {
	d, err := loadDocument(path)
	if err == nil {
		return d, nil
	}
	if list, ok := diag.FromError(err); ok {
		return nil, list
	}
	return nil, diag.List{diag.Errorf(diag.CodePackageLoad, path, 0, "cannot read TANGDOWN document: %v", err)}
}
