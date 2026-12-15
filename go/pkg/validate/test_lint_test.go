//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestLint — unguarded internal-body do statements warn, the newsletter fixed form and the parser fixtures stay silent
package validate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestLint checks the tick idempotency lint on the newsletter pair: the warn
// form's `every 15m` body holds `do mailer.sendDigest when 'can send digest'`
// with no `once` guard and draws exactly one warning (the same do in the
// provides body does not), while the fixed form (both internal dos guarded by
// once) and the americano, access and transfer fixtures produce none.
func TestLint(t *testing.T) {
	warn, err := parser.Parse("../../test/newsletter-tick-warn.md")
	if err != nil {
		t.Fatalf("Parse(warn): %v", err)
	}
	line := warn.Internals[0].Execs[0].Line
	w := Lint(warn)
	if len(w) != 1 || !strings.Contains(w[0], fmt.Sprintf(":%d: warning: internal line %d: do mailer.sendDigest has no once guard", line, warn.Internals[0].Line)) {
		t.Errorf("Lint(warn) = %v, want one unguarded-do warning at line %d", w, line)
	}

	for _, p := range []string{"../../test/newsletter-tick-fixed.md", "../parser/testdata/americano.md", "../parser/testdata/access.md", "../parser/testdata/transfer.md"} {
		doc, err := parser.Parse(p)
		if err != nil {
			t.Fatalf("Parse(%s): %v", p, err)
		}
		if w := Lint(doc); len(w) != 0 {
			t.Errorf("Lint(%s) = %v, want no warnings", p, w)
		}
	}
}
