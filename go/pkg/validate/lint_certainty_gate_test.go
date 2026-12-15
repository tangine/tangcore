//ff:func feature=tango type=validator control=sequence
//ff:what TestLintCertaintyGate — Lint surfaces an unreachable certainty gate from a parsed document
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
)

func TestLintCertaintyGate(t *testing.T) {
	src := "## tango:Subject\n- this document is `g` of `p`\n\n" +
		"## tango:Cases\n- in case of `c`\n  1. `n` is a general rule\n\n" +
		"## tango:Provides\n- provides `p`\n  1. do `f` when `c` if at most 50% certain\n"
	doc, err := parser.ParseSource(src, "g.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	w := Lint(doc)
	if len(w) != 1 || !strings.Contains(w[0], `g.md:10: warning: provides "p" gate`) || !strings.Contains(w[0], "never passes") {
		t.Fatalf("Lint = %v, want one never-passes warning", w)
	}
}
