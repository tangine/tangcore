//ff:func feature=tango type=util control=sequence
//ff:what fuzzRoundTrip — a valid encoded document must survive WriteDoc→ReadDoc with the same AST
package tangeul

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/stream"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// fuzzRoundTrip encodes src with c. Source the codec rejects, or whose AST
// Validate rejects (the reference errors encode is to report), is skipped;
// anything else must write, read back, pass the tiling gate and equal the
// encoder's AST up to Line — the in-memory form of encode→Save→Load. A document
// whose rules carry `{…}` arguments or whose provides body holds do statements
// has no stream form: WriteDoc must reject it with the explicit
// cannot-be-encoded error.
func fuzzRoundTrip(t *testing.T, c doc.Codec, src []byte) {
	d, err := c.Encode(src, "fuzz.md")
	if err != nil || validate.Validate(d.AST) != nil {
		return
	}
	b, err := stream.WriteDoc(d)
	if hasRuleArgs(d.AST) {
		if err == nil || !strings.Contains(err.Error(), "rule arguments cannot be encoded") {
			t.Fatalf("%s: WriteDoc of rule arguments: err = %v, want the explicit cannot-be-encoded error", c.Locale(), err)
		}
		return
	}
	if hasEndpointDo(d.AST) {
		if err == nil || !strings.Contains(err.Error(), "a do statement cannot be encoded") {
			t.Fatalf("%s: WriteDoc of a provides do statement: err = %v, want the explicit cannot-be-encoded error", c.Locale(), err)
		}
		return
	}
	if err != nil {
		t.Fatalf("%s: WriteDoc of a valid document: %v", c.Locale(), err)
	}
	got, err := stream.ReadDoc(b)
	if err != nil {
		t.Fatalf("%s: ReadDoc of a written document: %v", c.Locale(), err)
	}
	if err := doc.VerifyTiling(got); err != nil {
		t.Fatalf("%s: tiling after round trip: %v", c.Locale(), err)
	}
	got.AST.Path = d.AST.Path
	if !EqualIgnoringLine(d.AST, got.AST) {
		t.Fatalf("%s: AST drifted through .geul", c.Locale())
	}
}
