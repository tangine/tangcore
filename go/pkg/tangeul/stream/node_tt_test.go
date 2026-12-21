//ff:func feature=tangdown type=util control=sequence
//ff:what nodeTT — test helper: a TID table mapping one statement coordinate to an Edge Id
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// nodeTT returns a TID table whose only entry maps ref to id (pass id 0x10000 to
// make that node's own Edge Id overflow the 1-word width). The name maps are
// empty and non-primary ids start at 1.
func nodeTT(ref doc.StmtRef, id tangine.TID) *tidTable {
	return &tidTable{
		byRef:       map[string]tangine.TID{tidKey(ref): id},
		aliasByName: map[string]tangine.TID{},
		caseByName:  map[string]tangine.TID{},
		nodeByCase:  map[string]tangine.TID{},
		primaryEnd:  1,
	}
}
