//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestValidateReferencesLineOrder — encode-time dangling references are reported top to bottom, not grouped by check
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateReferencesLineOrder pins that ValidateReferences sorts its
// violations by .md line: the checks run per kind (attack, supersede, ...,
// endpoint, using alias ...), so without sorting a document whose dangling
// references are interleaved comes out as 10, 14, 9 instead of 9, 10, 14.
func TestValidateReferencesLineOrder(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:See\n- see `m` from `x/m`\n\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule using `q`.`a`\n  2. don't `a` when `ghost attacker`\n\n" +
		"## tangdown:Provides\n- provides `p`\n  1. do `m`.`f` when `ghost case`\n"
	doc, err := parser.ParseSource(src, "o.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	verr := ValidateReferences(doc)
	if verr == nil {
		t.Fatal("ValidateReferences accepted dangling references")
	}
	lines := strings.Split(verr.Error(), "\n")
	list, _ := diag.FromError(verr)
	prev := 0
	for _, d := range list {
		n := d.Pos.Line
		if n < prev || n == 0 {
			t.Fatalf("violations out of line order:\n%v", verr)
		}
		prev = n
	}
	if len(lines) != 3 {
		t.Fatalf("want 3 violations, got %d:\n%v", len(lines), verr)
	}
}
