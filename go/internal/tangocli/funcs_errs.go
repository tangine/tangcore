//ff:func feature=cli type=command control=iteration dimension=1
//ff:what funcsErrs — the gen.CheckFuncs errors of documents whose diagnostics hold no error
package tangocli

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// funcsErrs checks every document of docs against the Funcs registries of the
// packages it calls (gen.CheckFuncs) and returns its TGV-033…037 and TGV-040
// diagnostics in document order. Nothing is checked when diags holds an error: the Funcs check reads
// only valid documents.
func funcsErrs(diags diag.List, docs []*ast.Document) diag.List {
	ctx := toulmin.NewContext()
	ctx.Set("errors", len(diags.Filter(diag.Error)))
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
