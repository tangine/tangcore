//ff:func feature=check type=command control=iteration dimension=1
//ff:what funcsErrs — the gen.CheckFuncs errors of documents whose diagnostics hold no error
package check

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// funcsErrs checks every document of docs against the Funcs registries of the
// packages it calls (gen.CheckFuncs) and returns its TGV-033…037 and TGV-040
// diagnostics in document order. Nothing is checked when diags holds an error: the Funcs check reads
// only valid documents.
func funcsErrs(diags diag.List, docs []*ast.Document) diag.List {
	ctx := tangine.NewContext()
	ctx.Set("errors", len(diags.Filter(diagnostic.LevelCheck)))
	var out diag.List
	documents := make([]func() error, 0, len(docs))
	for _, doc := range docs {
		documents = append(documents, func() error {
			l, _ := diag.FromError(gen.CheckFuncs(doc))
			out = append(out, l...)
			return nil
		})
	}
	ctx.Set("documents", documents)
	if err := check.InspectHosts(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
