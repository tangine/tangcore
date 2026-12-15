//ff:func feature=tango type=parser control=sequence
//ff:what defSpecKo — read a definition's tail after 뜻한다: none, or ', 타입 <심볼>' (defTailPatKo)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// defSpecKo reads the tokens after a definition's 뜻한다: none yields no spec
// reference, ', 타입 <심볼>' (defTailPatKo) yields it (with its span in it),
// and anything else is reported by defTailMissKo.
func defSpecKo(tail []tokKo, it scan.Item, path string) (*ast.Ref, error) {
	if len(tail) == 0 {
		return nil, nil
	}
	caps, ok := matchPatternKo(defTailPatKo, tail)
	if !ok {
		return nil, defTailMissKo(tail, it, path)
	}
	ref := refAtKo(it, caps["spec"][0])
	return &ref, nil
}
