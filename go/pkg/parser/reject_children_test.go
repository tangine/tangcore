//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRejectChildren — no error without children; an error at the first child's line otherwise
package parser

import (
	"strings"
	"testing"
)

func TestRejectChildren(t *testing.T) {
	if err := rejectChildren(item{Text: "see `a` from `b`", Line: 3}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	it := item{Text: "see `a` from `b`", Line: 3, Children: []item{{Text: "x", Line: 4}}}
	err := rejectChildren(it, "f.md")
	if err == nil || !strings.HasPrefix(err.Error(), "f.md:4: unexpected nested item \"x\": the statement at line 3") {
		t.Fatalf("expected an error at line 4, got %v", err)
	}
}
