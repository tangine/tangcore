//ff:func feature=tango type=analyzer control=iteration dimension=1
//ff:what findEndpoint — looks up a tango:Provides endpoint by name
package effects

import "github.com/toulminhq/tangocore/go/pkg/ast"

// findEndpoint returns the endpoint named name in doc, or nil if absent.
func findEndpoint(doc *ast.Document, name string) *ast.Endpoint {
	for i := range doc.Provides {
		if doc.Provides[i].Name == name {
			return &doc.Provides[i]
		}
	}
	return nil
}
