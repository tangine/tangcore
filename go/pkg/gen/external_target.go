//ff:func feature=tangdown type=codegen control=sequence
//ff:what external_target — external Tangdown package resolution
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func externalTarget(doc *ast.Document, cache map[string]*funcsTable, alias, kind, name string, at ast.Span) diag.List {
	if alias == "" {
		return nil
	}
	see, ok := findSee(doc, alias)
	if !ok || !externalModule(see.Package) {
		if kind == "system" {
			return diag.List{diag.Errorf(diag.CodeRefKind, doc.Path, at.Line, "external system %q requires a full module path", name)}
		}
		return nil
	}
	t := lookupFuncsTable(doc, alias, cache)
	if t.Problem != "" || t.Exports[kind+"."+name] != "" {
		return nil
	}
	return diag.List{diag.Errorf(diag.CodeMissingCase, doc.Path, at.Line, "%s does not export %s %q", see.Package, kind, name)}
}
