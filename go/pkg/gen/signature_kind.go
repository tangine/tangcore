//ff:func feature=tangdown type=analyzer control=selection
//ff:what signatureKind — classifies a function signature as a rule, a do, or invalid
package gen

import goast "go/ast"

// signatureKind mirrors tangine.KindOf on the source signature: parameters
// (Context, Backing); results (float64, any) make a rule, a single error makes
// a do, anything else is invalid. Context and Backing match by type name with
// any package qualifier. The old rule results (bool, any) are still accepted
// as the engine still accepts them (deprecated, removed in the next cleanup).
func signatureKind(ft *goast.FuncType) funcKind {
	params := fieldTypes(ft.Params)
	results := fieldTypes(ft.Results)
	if len(params) != 2 || !isNamedType(params[0], "Context") || !isNamedType(params[1], "Backing") {
		return funcKindInvalid
	}
	switch {
	case len(results) == 1 && isIdent(results[0], "error"):
		return funcKindDo
	case len(results) == 2 && (isIdent(results[0], "float64") || isIdent(results[0], "bool")) && isAnyType(results[1]):
		return funcKindRule
	}
	return funcKindInvalid
}
