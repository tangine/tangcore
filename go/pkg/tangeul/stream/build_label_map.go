//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what buildLabelMap — group a statement's label edges into per-node ordered label lists
package stream

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// buildLabelMap resolves each label edge's Text and groups the strings by their
// src node TID, preserving emission order (name first, then a field's type). A
// label edge pointing at an unknown Text is a hard error.
func buildLabelMap(d *dec, labelEdges []tangine.EdgePacket) (map[tangine.TID][]string, error) {
	labels := map[tangine.TID][]string{}
	for _, le := range labelEdges {
		txt, ok := d.texts[tangine.TID(le.DstTID)]
		if !ok {
			return nil, errors.New("tangeul/stream: label edge references unknown Text")
		}
		labels[tangine.TID(le.Src)] = append(labels[tangine.TID(le.Src)], txt)
	}
	return labels, nil
}
