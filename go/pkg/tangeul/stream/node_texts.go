//ff:func feature=tangdown type=util control=sequence
//ff:what nodeTexts — a rule node's `with` and `grounded on` strings from its F_WITH/F_GROUNDS lists
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// nodeTexts resolves p's With and Grounds TEXT lists (textsOf), failing on an
// unknown Edge Id in either.
func nodeTexts(d *dec, p tangine.NodePacket) (with, grounds []string, err error) {
	if with, err = textsOf(d, p.With); err != nil {
		return nil, nil, err
	}
	if grounds, err = textsOf(d, p.Grounds); err != nil {
		return nil, nil, err
	}
	return with, grounds, nil
}
