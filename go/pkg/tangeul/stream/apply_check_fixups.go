//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what applyCheckFixups — fill each deferred `checking` target case name once all names are known
package stream

import "github.com/tangine/tangcore/go/pkg/ast"

// applyCheckFixups resolves every deferred `checking` reference: verdict
// composition can target a case declared later, so the node's Checking field is
// filled here from the completed node-name map.
func applyCheckFixups(d *dec) error {
	for _, f := range d.checkFixups {
		name, err := nodeNameOf(d, f.tid)
		if err != nil {
			return err
		}
		d.ast.Cases[f.caseIdx].Nodes[f.slotIdx].Checking = &ast.Ref{Name: name}
	}
	return nil
}
