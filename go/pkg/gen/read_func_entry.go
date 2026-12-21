//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what readFuncEntry — reads one FuncEntry literal's Fn kind and Usage names
package gen

import goast "go/ast"

// readFuncEntry reads a keyed FuncEntry literal: Fn gives the kind, Usage the
// in/out names (an omitted Usage is the empty Usage). A value that is not a
// composite literal, or a positional literal, yields an entry whose kind and
// names are unknown, so only its listing is checked.
func readFuncEntry(value goast.Expr, files []*goast.File) funcsEntry {
	lit, ok := value.(*goast.CompositeLit)
	if !ok {
		return funcsEntry{}
	}
	e := funcsEntry{UsageKnown: true}
	for _, el := range lit.Elts {
		kv, ok := el.(*goast.KeyValueExpr)
		if !ok {
			return funcsEntry{}
		}
		switch field, _ := kv.Key.(*goast.Ident); {
		case field == nil:
		case field.Name == "Fn":
			e.Kind = fnKind(kv.Value, files)
		case field.Name == "Usage":
			e.In, e.Out, e.UsageKnown = usageNamesOf(kv.Value)
		}
	}
	return e
}
