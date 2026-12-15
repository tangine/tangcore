//ff:func feature=tango type=parser control=sequence
//ff:what applyEndpointChild — parse one required/do child of a provides endpoint onto it
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// applyEndpointChild parses child as a "`field` is required" declaration or,
// failing that, a do statement (applyEndpointExec — run/check/undo rejected)
// and appends it onto ep.
func applyEndpointChild(ep *ast.Endpoint, child item, path string) error {
	req, ok, err := parseRequireItem(child, path)
	if err != nil {
		return err
	}
	if ok {
		ep.Requires = append(ep.Requires, req)
		return nil
	}
	return applyEndpointExec(ep, child, path)
}
