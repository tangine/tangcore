//ff:func feature=tangdown type=parser control=sequence
//ff:what TestEncode — Encode returns a tiled en Doc for valid input and the parser's error (no Doc) for invalid input
package en

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

func TestEncode(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	d, err := ENCodec{}.Encode([]byte(src), "f.md")
	if err != nil || d.Locale != "en" || string(d.Source) != src {
		t.Fatalf("unexpected %+v %v", d, err)
	}
	if err := doc.VerifyTiling(d); err != nil {
		t.Fatalf("VerifyTiling: %v", err)
	}
	d, err = ENCodec{}.Encode([]byte(src+"  * bad\n"), "f.md")
	if err == nil || d != nil || !strings.HasPrefix(err.Error(), "f.md:7: unreadable line") {
		t.Fatalf("expected a parser error at line 7 and no Doc, got %v %v", d, err)
	}
}
