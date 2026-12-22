//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what bindProvides — use generated Go identifiers for imported endpoints without changing the parsed document
package gen

import (
	"slices"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func bindProvides(doc *ast.Document, cache map[string]*funcsTable) *ast.Document {
	if len(cache) == 0 {
		return doc
	}
	bind := func(steps []ast.Exec) []ast.Exec {
		out := slices.Clone(steps)
		for i, e := range out {
			if e.Func == nil || cache[e.Func.Alias] == nil {
				continue
			}
			if name := cache[e.Func.Alias].Exports["provides."+e.Func.Name]; name != "" {
				ref := *e.Func
				ref.Name = name
				out[i].Func = &ref
			}
		}
		return out
	}
	d := *doc
	d.Provides = slices.Clone(doc.Provides)
	for i, e := range d.Provides {
		d.Provides[i].Execs = bind(e.Execs)
	}
	d.Internals = slices.Clone(doc.Internals)
	for i, e := range d.Internals {
		d.Internals[i].Execs = bind(e.Execs)
	}
	d.Systems = slices.Clone(doc.Systems)
	for i, s := range d.Systems {
		d.Systems[i].Observations = bind(s.Observations)
		d.Systems[i].Actions = bind(s.Actions)
	}
	return &d
}
