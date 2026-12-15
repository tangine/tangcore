//ff:func feature=tango type=parser control=sequence
//ff:what endpointExecKo — parse an 업무-body do statement onto the endpoint (진행한다·판정한다·되돌린다 rejected)
package ko

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// endpointExecKo parses it as a do statement (bodyDoKo — 진행한다·판정한다 and
// 되돌린다 are rejected) and appends it to ep.Execs.
func endpointExecKo(ep *ast.Endpoint, it scan.Item, path string) error {
	exec, err := bodyItemKo(it, fmt.Sprintf("업무 %q", ep.Name), path)
	if err != nil {
		return err
	}
	ep.Execs = append(ep.Execs, exec)
	return nil
}
