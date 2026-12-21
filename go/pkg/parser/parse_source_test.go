//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseSource — success, malformed header, section order, collected item errors, and required-section branches
package parser

import (
	"strings"
	"testing"
)

func TestParseSource(t *testing.T) {
	const ok = "\uFEFF# Title\n\n## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n"
	doc, err := ParseSource(ok, "f.md")
	if err != nil || doc.Subject != "t" || len(doc.Cases) != 1 || doc.Path != "f.md" {
		t.Fatalf("unexpected %+v %v", doc, err)
	}
	for _, tc := range []struct{ src, want string }{
		{"##tangdown:Subject\n", "f.md:1: malformed tangdown section header"},
		{"## tangdown:Cases\n- in case of `c`\n## tangdown:Subject\n- this document is `t` of `p`\n", "f.md:3: tangdown:Subject appears out of order"},
		{"## tangdown:Subject\n- this document is `t` of `p`\n## tangdown:Cases\n- in case of `c`\n  1. bogus\n", "f.md:5: unrecognized case statement"},
		{"## tangdown:Subject\n- this document is `t` of `p`\n", "f.md:1: at least one of tangdown:Cases, tangdown:Provides, tangdown:Internal sections is required"},
	} {
		if _, err := ParseSource(tc.src, "f.md"); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
		}
	}
}
