//ff:type feature=cli type=model
//ff:what jsonListLoader — the CLI's built-in `JSON list` definition loader (a file holding one JSON []string)
package tangocli

// jsonListLoader implements materialize.DefinitionLoader for the `JSON list`
// loader type the TANGEUL docs use (`- `x` reads `JSON list` from "./x.json"`):
// the file must hold exactly one JSON array of strings, the same shape as an
// inline list Definition.
type jsonListLoader struct{}
