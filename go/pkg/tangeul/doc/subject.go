//ff:type feature=tangdown type=model
//ff:what Subject — the tangdown:Subject element ResolveStmt hands to a renderer: package name and document name
package doc

// Subject is the element ResolveStmt returns for the tangdown:Subject statement
// (this document is `Name` of `Package`): ast.Document.Package and
// ast.Document.Subject.
type Subject struct {
	Package string
	Name    string
}
