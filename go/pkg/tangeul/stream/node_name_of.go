//ff:func feature=tangdown type=util control=sequence
//ff:what nodeNameOf — the recorded name of a node Edge Id, or an error when the stream never declared it
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// nodeNameOf resolves tid to the name its declaring node recorded. A reference
// to an Edge Id no node declared (a damaged or hand-made stream) is an error
// instead of a silent empty name.
func nodeNameOf(d *dec, tid tangine.TID) (string, error) {
	name, ok := d.nodeName[tid]
	if !ok {
		return "", fmt.Errorf("tangeul/stream: edge references undeclared node Edge Id %d", tid)
	}
	return name, nil
}
