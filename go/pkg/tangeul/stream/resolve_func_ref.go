//ff:func feature=tangdown type=util control=sequence
//ff:what resolveFuncRef — rebuild an ast.Ref from a Func node's recorded alias TID and name
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// resolveFuncRef rebuilds the ast.Ref a referring node/edge pointed at through a
// Func node TID: the recorded package alias TID resolves to its alias name
// (empty for a local reference), and the function name is the Func node's label.
// An unregistered Func node TID is a hard error — the stream is malformed.
func resolveFuncRef(d *dec, fTID tangine.TID) (ast.Ref, error) {
	fi, ok := d.funcRef[fTID]
	if !ok {
		return ast.Ref{}, fmt.Errorf("tangeul/stream: function reference to unknown Func node %d", fTID)
	}
	var alias string
	if fi.alias != 0 {
		name, err := nodeNameOf(d, fi.alias)
		if err != nil {
			return ast.Ref{}, err
		}
		alias = name
	}
	return ast.Ref{Alias: alias, Name: fi.name}, nil
}
