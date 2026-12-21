//ff:func feature=tangdown type=util control=sequence
//ff:what TestDecodePrefixItem — decodes a TEXT, registering its Edge Id, and rejects repeated Ids and bad records
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// TestDecodePrefixItem covers the TEXT path, its decode error, and a repeated
// Edge Id.
func TestDecodePrefixItem(t *testing.T) {
	d := newDec(testWire)
	tw, _ := tangine.EncodeText(tangine.TextPacket{TID: 4, Bytes: []byte("hello")}, testWire)
	if err := decodePrefixItem(d, rawOf(t, tw)); err != nil || d.texts[4] != "hello" || !d.seen[4] {
		t.Fatalf("text: %v %v", err, d.texts)
	}
	if err := decodePrefixItem(d, rawOf(t, tw)); err == nil {
		t.Fatal("repeated Edge Id: want error")
	}
	badText := rawPacket{Class: classPayload, Rec: core.Record{Kind: core.KindEdge, Codec: core.CodecIssuer1Word, Issuer: []core.Word{0}, Format: tangine.FormatText}}
	if err := decodePrefixItem(d, badText); err == nil {
		t.Fatal("bad text: want error")
	}
}
