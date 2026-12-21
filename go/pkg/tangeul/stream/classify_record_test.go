//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestClassifyRecord — each record family gets its reader class; foreign records and the removed PREDICATE-DECLARE fail
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

func TestClassifyRecord(t *testing.T) {
	iss := func(f uint16) core.Record {
		return core.Record{Kind: core.KindEdge, Codec: core.CodecIssuer1Word, Issuer: []core.Word{0}, Format: f}
	}
	cases := []struct {
		r    core.Record
		want recClass
	}{
		{core.Record{Kind: core.KindEdge, Codec: tangine.CodecCaseDeclare}, classNode},
		{core.Record{Kind: core.KindEdge, Codec: tangine.CodecDo}, classLink},
		{iss(tangine.FormatText), classPayload},
		{iss(tangine.FormatProse), classControl},
		{iss(tangine.FormatSource), classSource},
	}
	for _, c := range cases {
		if got, err := classifyRecord(c.r); err != nil || got != c.want {
			t.Fatalf("%+v: %d %v", c.r, got, err)
		}
	}
	for _, bad := range []core.Record{{Kind: core.KindMeta}, iss(0xCFFF), {Kind: core.KindEdge, Codec: tangine.CodecPredicateDeclare}} {
		if _, err := classifyRecord(bad); err == nil {
			t.Fatalf("%+v: want error", bad)
		}
	}
}
