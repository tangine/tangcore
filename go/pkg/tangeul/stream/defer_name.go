//ff:func feature=tangdown type=util control=sequence
//ff:what deferName — fill a node-name reference now if the node is known, else once every node is read
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// deferName gives set the name of node tid: at once when the node has already
// been read, otherwise after the walk (applyLateNames), since an edge may
// precede the node it names within a case. The caller appends the referring
// AST element before calling, so set can index it. what describes the
// referring element for the undeclared-node error.
func deferName(d *dec, tid tangine.TID, what string, set func(name string)) {
	if name, ok := d.nodeName[tid]; ok {
		set(name)
		return
	}
	d.late = append(d.late, lateName{tid: tid, what: what, set: set})
}
