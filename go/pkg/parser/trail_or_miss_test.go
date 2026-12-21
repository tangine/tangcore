//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTrailOrMiss — a parse error settled as text left over (TGP-015), a broken form (TGP-014) or no form (TGP-013)
package parser

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestTrailOrMiss(t *testing.T) {
	accept := func(want string) func(item) error {
		return func(c item) error {
			if c.Text == want {
				return nil
			}
			return errors.New("no")
		}
	}
	syntax := errAt("t.md", 3, diag.CodeSyntax, "broken")
	cases := []struct {
		name string
		text string
		err  error
		try  func(item) error
		want string
	}{
		{"whole statement then leftover", "`r` uses `f`.`R` extra words", syntax, accept("`r` uses `f`.`R`"), diag.CodeTrailingText},
		{"leftover opening a clause", "`r` uses `f`.`R`, broken", syntax, accept("`r` uses `f`.`R`"), diag.CodeSyntax},
		{"no cut, keyword present", "`r` uses nothing", syntax, accept("x"), diag.CodeSyntax},
		{"no cut, no keyword", "whatever words", syntax, accept("x"), diag.CodeUnknownStatement},
		{"nil try cuts nothing", "`r` uses `f`.`R` extra", syntax, nil, diag.CodeSyntax},
		{"other code kept", "`r` uses `f`.`R` extra", errAt("t.md", 3, diag.CodeNumber, "n"), accept("`r` uses `f`.`R`"), diag.CodeNumber},
		{"other line kept", "whatever", errAt("t.md", 4, diag.CodeSyntax, "nested"), accept("x"), diag.CodeSyntax},
	}
	for _, c := range cases {
		err := trailOrMiss(item{Text: c.text, Line: 3}, c.err, c.try, "uses")
		if le := (*lineError)(nil); !errors.As(err, &le) || le.Code != c.want {
			t.Errorf("%s: got %v, want %s", c.name, err, c.want)
		}
	}
	plain := errors.New("plain")
	if err := trailOrMiss(item{Text: "x", Line: 3}, plain, nil); err != plain {
		t.Errorf("a non-line error: got %v, want it kept", err)
	}
}
