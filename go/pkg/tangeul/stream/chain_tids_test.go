//ff:func feature=tango type=util control=sequence
//ff:what TestChainTIDs — node Edge Ids recovered from the first n-1 edges of an expansion
package stream

import (
	"reflect"
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
)

// TestChainTIDs recovers 1, 2, 3 from a three-node expansion.
func TestChainTIDs(t *testing.T) {
	rel := []toulmin.EdgePacket{{Src: 1, DstTID: 2}, {Src: 1, DstTID: 3}, {Src: 2, DstTID: 3}}
	if got := chainTIDs(rel, 3); !reflect.DeepEqual(got, []toulmin.TID{1, 2, 3}) {
		t.Fatalf("chainTIDs = %v, want [1 2 3]", got)
	}
}
