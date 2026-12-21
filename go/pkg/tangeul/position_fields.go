//ff:type feature=tangdown type=model
//ff:what positionFields — the names of the statement source-position fields EqualIgnoringLine skips
package tangeul

// positionFields names the statement position fields of the AST, which a
// .geul stream does not carry (ast.Span fields are skipped by type).
var positionFields = map[string]bool{"Line": true, "Col": true, "EndLine": true, "EndCol": true}
