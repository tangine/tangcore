//ff:func feature=tango type=validator control=sequence
//ff:what checkSubjectPackage — rejects a Subject package name that is not a usable Go package clause
package validate

import (
	"go/token"

	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkSubjectPackage rejects a tango:Subject package name that gen cannot write
// verbatim as the package clause: a Go keyword (`package type`), anything that is
// not a Go identifier, the blank identifier `_`, or "main" (a main package
// without func main).
func checkSubjectPackage(doc *ast.Document) []error {
	pkg := doc.Package
	if token.IsKeyword(pkg) {
		return []error{errAt(doc.Path, orStmt(doc.PackageSpan, doc.SubjectSpan), diag.CodeSubjectPackage, "package name %q is a Go keyword", pkg)}
	}
	if !token.IsIdentifier(pkg) {
		return []error{errAt(doc.Path, orStmt(doc.PackageSpan, doc.SubjectSpan), diag.CodeSubjectPackage, "package name %q is not a Go identifier", pkg)}
	}
	if violates(check.CheckingReservedpackage, map[string]any{"package": pkg}) {
		return []error{errAt(doc.Path, orStmt(doc.PackageSpan, doc.SubjectSpan), diag.CodeSubjectPackage, "package name %q cannot be a generated package: gen writes no func main and needs a named package", pkg)}
	}
	return nil
}
