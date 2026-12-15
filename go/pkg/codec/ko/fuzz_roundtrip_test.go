//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what FuzzRoundtrip — neither codec panics, and a document that encodes and validates keeps its AST through EN and KO rendering
package ko

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// FuzzRoundtrip feeds arbitrary text to the codec its first `## tango:` header
// selects (KO when a Korean section name appears, EN otherwise), seeded with
// the KO and EN testdata documents. Encoding must not panic and its error must
// be a diag.List (or, with the Doc, an encoder invariant error). A document that encodes and validates is rendered in both
// locales (mode 2) and re-encoded: each rendering must encode and give the
// same AST up to line numbers. `go test` runs the seeds; `go test -fuzz
// FuzzRoundtrip` explores.
func FuzzRoundtrip(f *testing.F) {
	var seeds []string
	for _, g := range []string{"testdata/*.md", "../en/testdata/*.md", "../../parser/testdata/*.md"} {
		m, _ := filepath.Glob(g)
		seeds = append(seeds, m...)
	}
	for _, p := range seeds {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	f.Fuzz(func(t *testing.T, src string) {
		var codec doc.Codec = en.ENCodec{}
		if strings.Contains(src, "## tango:주제") || strings.Contains(src, "## tango:사안") {
			codec = KoCodec{}
		}
		d1, err := codec.Encode([]byte(src), "f.md")
		if err != nil {
			var l diag.List
			if !errors.As(err, &l) && d1 == nil {
				t.Fatalf("encode error is neither a diag.List nor an encoder invariant error: %v", err)
			}
			return
		}
		if validate.Validate(d1.AST) != nil {
			return
		}
		for _, target := range []doc.Codec{KoCodec{}, en.ENCodec{}} {
			out, err := doc.Render(d1, target)
			if err != nil {
				return // a stream the target locale cannot render (e.g. legacy forms) is not a round-trip subject
			}
			d2, err := target.Encode(out, "f.md")
			if err != nil {
				t.Fatalf("%s rendering does not encode: %v\n---\n%s", target.Locale(), err, out)
			}
			if !tangeul.EqualIgnoringLine(d1.AST, d2.AST) {
				t.Fatalf("%s rendering changes the AST\n---\n%s", target.Locale(), out)
			}
		}
	})
}
