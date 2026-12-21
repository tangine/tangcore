//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseLiteral — the definition literal rule: quoted, unclosed, text after the quote, backtick, control character
package parser

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestParseLiteral(t *testing.T) {
	ok := map[string]string{`"a b"`: "a b", "plain words": "plain words"}
	for in, want := range ok {
		if got, err := parseLiteral(in, "t.md", 1); err != nil || got != want {
			t.Errorf("parseLiteral(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`"abc`, `"a" extra`, "a`b", "a\x01b"} {
		_, err := parseLiteral(in, "t.md", 1)
		if le := (*lineError)(nil); !errors.As(err, &le) || le.Code != diag.CodeLiteral {
			t.Errorf("parseLiteral(%q) = %v, want TGP-017", in, err)
		}
	}
}
