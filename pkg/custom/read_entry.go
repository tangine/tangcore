//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what readEntry — Funcs 항목 값을 keyed FuncEntry 리터럴로 읽는다(Fn 식·Usage 문자열). 읽을 수 없으면 그 까닭
package custom

import "go/ast"

// readEntry reads the value v of a Funcs entry: a composite literal, its
// type elided or written <toulmin>.FuncEntry (q), with keyed fields only
// (entryField). The second result is "" when it reads, otherwise why it
// does not, to follow "Funcs entry <name>" in a TSV-007 message.
func readEntry(v ast.Expr, q qualifiers) (rawEntry, string) {
	lit, ok := v.(*ast.CompositeLit)
	if !ok || lit.Type != nil && typeKey(lit.Type, q) != "toulmin.FuncEntry" {
		return rawEntry{}, "is not a FuncEntry literal {Fn: Name, Usage: ...}"
	}
	var raw rawEntry
	for _, el := range lit.Elts {
		if why := raw.field(el); why != "" {
			return rawEntry{}, why
		}
	}
	return raw, ""
}
