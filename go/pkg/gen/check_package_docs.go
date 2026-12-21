//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what checkPackageDocs — GeneratePackage's input check: documents given, one options per document, one declared package
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkPackageDocs returns an error when GeneratePackage cannot generate docs
// as one Go package: no documents, a number of options other than one per
// document, or a document whose declared package (tangdown:Subject) differs from
// the first document's.
func checkPackageDocs(docs []*ast.Document, opts []GenerateOptions) error {
	if len(docs) == 0 {
		return fmt.Errorf("gen: package: no documents")
	}
	if len(opts) != len(docs) {
		return fmt.Errorf("gen: package: %d documents but %d options", len(docs), len(opts))
	}
	for _, d := range docs[1:] {
		if d.Package != docs[0].Package {
			return fmt.Errorf("gen: package: %s declares package %q, %s declares %q", d.Path, d.Package, docs[0].Path, docs[0].Package)
		}
	}
	return checkCaseBindings(docs)
}
