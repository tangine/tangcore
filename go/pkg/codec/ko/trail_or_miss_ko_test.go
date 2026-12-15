//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestTrailOrMissKo — a KO statement error settled as text left over (TGP-015), a broken form (TGP-014) or no form (TGP-013)
package ko

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestTrailOrMissKo(t *testing.T) {
	accept := func(want string) func(scan.Item) error {
		return func(c scan.Item) error {
			if c.Text == want {
				return nil
			}
			return errors.New("no")
		}
	}
	syntax := errAtKo("t.md", 3, diag.CodeSyntax, "broken")
	cases := []struct {
		name, text string
		err        error
		want       string
	}{
		{"whole statement then leftover", "`r` 은 일반 규칙이다 덤", syntax, diag.CodeTrailingText},
		{"leftover opening a clause", "`r` 은 일반 규칙이다 `s`", syntax, diag.CodeSyntax},
		{"leftover particle", "`r` 은 일반 규칙이다 을", syntax, diag.CodeSyntax},
		{"no cut, keyword present", "`r` 은 이상한 규칙이다", syntax, diag.CodeSyntax},
		{"no cut, no keyword", "아무 말", syntax, diag.CodeUnknownStatement},
		{"unclosed delimiter kept", "`r 은 일반 규칙이다", syntax, diag.CodeSyntax},
		{"other code kept", "`r` 은 일반 규칙이다 덤", errAtKo("t.md", 3, diag.CodeNumber, "n"), diag.CodeNumber},
		{"other line kept", "아무 말", errAtKo("t.md", 4, diag.CodeSyntax, "nested"), diag.CodeSyntax},
	}
	for _, c := range cases {
		err := trailOrMissKo(scan.Item{Text: c.text, No: 3}, c.err, accept("`r` 은 일반 규칙이다"), "규칙이다")
		if codeOfKo(err) != c.want {
			t.Errorf("%s: got %v, want %s", c.name, err, c.want)
		}
	}
	plain := errors.New("plain")
	if err := trailOrMissKo(scan.Item{Text: "x", No: 3}, plain, nil); err != plain {
		t.Errorf("a non-position error: got %v, want it kept", err)
	}
}
