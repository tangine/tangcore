//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseBodyDo — a do statement is returned; run/check, undo, do syntax errors and other text are errors carrying the owner prefix
package parser

import (
	"strings"
	"testing"
)

func TestParseBodyDo(t *testing.T) {
	e, err := parseBodyDo(item{Text: "do `f` once", Line: 2}, `provides "p"`, "f.md")
	if err != nil || e.Func == nil || e.Func.Name != "f" || e.Node != "" || !e.Once || e.Line != 2 {
		t.Fatalf("unconditional do: got %+v, %v", e, err)
	}
	e, err = parseBodyDo(item{Text: "do `f` unless `c`", Line: 3}, `provides "p"`, "f.md")
	if err != nil || e.Node != "c" || !e.Unless {
		t.Fatalf("unless do: got %+v, %v", e, err)
	}
	for _, tc := range []struct{ text, want string }{
		{"run `c`", `f.md:4: own: run/check statements are not accepted in a body; name the case in a do statement's condition`},
		{"check `c`", `f.md:4: own: run/check statements are not accepted in a body`},
		{"run c", `f.md:4: own: run/check statements are not accepted in a body`},
		{"undo `f` when `c`", `f.md:4: own: undo is not accepted in a body`},
		{"do `f` sometime `c`", `f.md:4: expected 'when' or 'unless' in do edge`},
		{"do not `x` when `y`", "f.md:4: own: unrecognized statement: \"do not `x` when `y`\""},
	} {
		_, err := parseBodyDo(item{Text: tc.text, Line: 4}, "own", "f.md")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %q, got %v", tc.text, tc.want, err)
		}
	}
}
