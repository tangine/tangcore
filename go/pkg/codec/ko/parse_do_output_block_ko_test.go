//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoOutputBlockKo — one/many entries, kebab names, spacing, and every malformed block
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoOutputBlockKo checks that parseDoOutputBlockKo reads one or more
// `name: 맥락["k"]` entries (kebab-case names, two-level paths, any spacing) and
// returns the text after '}', and rejects an empty block, a missing name or
// ':', a non-맥락 value, a malformed or three-level ctx path, and a missing ','
// or '}'. The names and 맥락 references get their byte spans (end 1+len(in)
// makes the columns count from the start of in).
func TestParseDoOutputBlockKo(t *testing.T) {
	outIn := "{ a: 맥락[\"x\"] ,token-hash:맥락[\"u\"][\"h\"] } 에"
	got, rest, err := parseDoOutputBlockKo(outIn, 1, 1+len(outIn), "t.md")
	want := []ast.DoOutput{
		{Key: "x", Name: "a", NameSpan: spanKo(1, 3, 4), KeySpan: spanKo(1, 6, 17)},
		{Key: "u", Sub: "h", Name: "token-hash", NameSpan: spanKo(1, 19, 29), KeySpan: spanKo(1, 30, 46)},
	}
	if err != nil || !reflect.DeepEqual(got, want) || rest != " 에" {
		t.Errorf("got %+v, %q, %v", got, rest, err)
	}
	for _, in := range []string{
		`{v: 맥락["judgments"]}`, `{v: 판정["준비"]}`,
		"{}",
		"{: 맥락[\"x\"]}",
		"{a 맥락[\"x\"]}",
		"{a: \"x\"}",
		"{a: 1}",
		"{a: 맥락[\"x\"}",
		"{a: 맥락[\"x\"][\"y\"][\"z\"]}",
		"{a: 맥락[\"x\"] b: 맥락[\"y\"]}",
		"{a: 맥락[\"x\"]",
		"{a: 맥락[\"x\"],}",
	} {
		if _, _, err := parseDoOutputBlockKo(in, 1, 1+len(in), "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
