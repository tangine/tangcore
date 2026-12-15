//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseProvidesSection — parse the tango:Provides section's endpoints
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// parseProvidesSection parses each "provides `name`" endpoint entry. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseProvidesSection(sec section, path string) ([]ast.Endpoint, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	eps := make([]ast.Endpoint, 0, len(items))
	for _, it := range items {
		ep, err := parseEndpointItem(it, path)
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		eps = append(eps, ep)
	}
	return eps, joinErrors(errs)
}
