//ff:func feature=tango type=parser control=sequence
//ff:what applyEndpointExec — parse a provides-body do statement onto the endpoint
package parser

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// applyEndpointExec parses child as a do statement (parseBodyDo: run/check
// and undo are rejected) and appends it to ep.Execs.
func applyEndpointExec(ep *ast.Endpoint, child item, path string) error {
	exec, err := parseBodyDo(child, fmt.Sprintf("provides %q", ep.Name), path)
	if err != nil {
		return err
	}
	ep.Execs = append(ep.Execs, exec)
	return nil
}
