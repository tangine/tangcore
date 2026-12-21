//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what textsOf — the strings of a list of TEXT Edge Ids, in order; an unknown Edge Id is an error
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// textsOf resolves TEXT Edge Ids (a node's F_WITH or F_GROUNDS list) to their
// strings in order; nil for an empty list. An Edge Id no TEXT record declared
// (a damaged stream) is an error rather than an empty string.
func textsOf(d *dec, ids []tangine.TID) ([]string, error) {
	var out []string
	for _, id := range ids {
		s, ok := d.texts[id]
		if !ok {
			return nil, fmt.Errorf("tangeul/stream: node references unknown Text %d", id)
		}
		out = append(out, s)
	}
	return out, nil
}
