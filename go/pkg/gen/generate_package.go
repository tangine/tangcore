//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what GeneratePackage — emit the documents of one TANGDOWN package as one Go package: one file per document plus one shared helper file
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// GeneratePackage generates the documents of one TANGDOWN package (the documents
// of one directory, declaring one package — registry.DiagnosePackage checks
// them together) as one Go package. files[i] is the Go file of docs[i],
// generated with opts[i] (its own Loaders and Imports, registry.TangdownImports)
// like GenerateWithOptions but without the shared tangdown* helpers; helpers is
// one more Go file of the same package holding those helpers once
// (renderHelperFile, the union of what the documents need). A document calls
// a case another document of the package declares as Checking<Case>, and
// judges it in a do condition or an until clause through <case>Graph — the
// same package-level names, so the files compile together. The caller names
// the files; any names distinct within the directory do. The package check
// rejects the names that would collide across the files (TGV-025, TGV-030).
// The error is checkPackageDocs's, or the first document's that cannot be
// generated.
func GeneratePackage(docs []*ast.Document, opts []GenerateOptions) (files []string, helpers string, err error) {
	if err := checkPackageDocs(docs, opts); err != nil {
		return nil, "", err
	}
	helpers, err = renderHelperFile(docs[0].Package, packageHelperFlags(docs))
	if err != nil {
		return nil, "", err
	}
	files = make([]string, len(docs))
	for i, d := range docs {
		if files[i], err = generateDocument(d, opts[i], false); err != nil {
			return nil, "", err
		}
	}
	return files, helpers, nil
}
