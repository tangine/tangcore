//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRequireOrderedBody — a numbered body item passes; a `- ` body item is an error naming its owner
package parser

import (
	"strings"
	"testing"
)

func TestRequireOrderedBody(t *testing.T) {
	if err := requireOrderedBody(item{Text: "run `c`", Ordered: true, Number: 1, Line: 3}, "internal", "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err := requireOrderedBody(item{Text: "run `c`", Line: 4}, "internal", "f.md")
	want := "f.md:4: internal body item \"run `c`\" must be a numbered list item (`1. `, `2. `, …), not `- `"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %q, got %v", want, err)
	}
}
