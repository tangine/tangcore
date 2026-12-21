//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestAssignPrefix — assignPrefix records TEXTs and short-circuits on error
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// TestAssignPrefix runs an empty prefix, an all-TEXT prefix, and a malformed
// record.
func TestAssignPrefix(t *testing.T) {
	text := func(id tangine.TID, s string) rawPacket {
		ws, _ := tangine.EncodeText(tangine.TextPacket{TID: id, Bytes: []byte(s)}, testWire)
		return rawOf(t, ws)
	}
	bad := rawPacket{Class: classPayload, Rec: core.Record{Kind: core.KindEdge, Codec: core.CodecIssuer1Word, Issuer: []core.Word{0}, Format: tangine.FormatText}}
	cases := []struct {
		prefix  []rawPacket
		wantErr bool
		texts   int
	}{
		{nil, false, 0},
		{[]rawPacket{text(1, "a"), text(2, "b")}, false, 2},
		{[]rawPacket{bad}, true, 0},
	}
	for i, c := range cases {
		d := newDec(testWire)
		err := assignPrefix(d, c.prefix)
		if (err != nil) != c.wantErr || len(d.texts) != c.texts {
			t.Fatalf("case %d: err %v texts %d", i, err, len(d.texts))
		}
	}
}
