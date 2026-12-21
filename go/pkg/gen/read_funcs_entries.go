//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what readFuncsEntries — reads the Funcs map literal into entries keyed by Go function name
package gen

import goast "go/ast"

// readFuncsEntries reads the Funcs initializer, which must be a composite
// literal whose keys are all string literals; otherwise (a function call, a
// constant key, …) it reports false and the alias is skipped.
func readFuncsEntries(value goast.Expr, files []*goast.File) (map[string]funcsEntry, bool) {
	lit, ok := value.(*goast.CompositeLit)
	if !ok {
		return nil, false
	}
	entries := map[string]funcsEntry{}
	for _, el := range lit.Elts {
		kv, ok := el.(*goast.KeyValueExpr)
		if !ok {
			return nil, false
		}
		name, ok := stringLiteral(kv.Key)
		if !ok {
			return nil, false
		}
		entries[name] = readFuncEntry(kv.Value, files)
	}
	return entries, true
}
