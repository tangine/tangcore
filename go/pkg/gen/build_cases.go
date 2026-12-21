//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what buildCases — renders every tangdown:Cases entry in document order
package gen

import "strings"

// buildCases renders every tangdown:Cases entry as a graph-builder function
// plus its package-level *tangine.Graph var, in document order.
func buildCases(w *strings.Builder, gc *genContext) error {
	for _, c := range gc.Doc.Cases {
		if err := renderCase(w, gc, c); err != nil {
			return err
		}
	}
	for _, s := range gc.Doc.Systems {
		renderSystem(w, gc.Doc.Subject, s)
	}
	return nil
}
