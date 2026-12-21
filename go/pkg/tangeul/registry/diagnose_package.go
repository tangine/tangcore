//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what DiagnosePackage — the package check: a directory's documents read as one TANGDOWN package, with the packages they refer to
package registry

import "github.com/tangine/tangcore/go/pkg/diag"

// DiagnosePackage checks the TANGDOWN documents of directory dir (.md with a
// `## tangdown:` section header, Korean or English, and .geul — a .geul beside
// its .md source is the same document and is not read again) as one package,
// reading every TANGDOWN package their See references reach (a See path that is
// a directory of TANGDOWN documents relative to the declaring document is a
// TANGDOWN package, anything else a Go package). It returns, in this order:
//
//   - TGV-032 for a directory that cannot be read (then nothing else);
//   - the parse diagnostics (TGP) of each document that does not parse, or a
//     TGV-032 for one that cannot be read — such a document is left out of
//     the checks below;
//   - TGV-029 / TGL-005 for the package names (packageNameDiags), TGV-030 for
//     a case, definition, rule or endpoint name two documents declare
//     (duplicateNameDiags), TGV-031 for a repeated document name
//     (duplicateDocDiags), TGV-025 for names of different documents that
//     become the same package-level Go identifier (identCollisionDiags — gen
//     generates the package as one Go package);
//   - per document, TGV-032 for a referenced TANGDOWN package that cannot be read
//     and the document's own TGV errors and TGL warnings, run knowing every
//     case of the package and the kind of every reference (memberDiags,
//     validate.DiagnoseInPackage: TGV-009, TGV-028 included);
//   - TGV-027 for a checking cycle across documents (crossDocCycleDiags);
//   - TGV-032 for every package load cycle found while following references.
//
// Each diagnostic carries the document path and the statement line (0 when
// the AST has none, as for the subject). It is CheckPackage without the
// documents.
func DiagnosePackage(dir string) diag.List {
	_, diags := CheckPackage(dir)
	return diags
}
