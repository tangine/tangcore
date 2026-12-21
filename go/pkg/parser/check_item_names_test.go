//ff:func feature=tangdown type=parser control=sequence
//ff:what TestCheckItemNames — struck items are skipped, bad names reported at the item line, good names pass
package parser

import (
	"strings"
	"testing"
)

func TestCheckItemNames(t *testing.T) {
	if err := checkItemNames(item{Text: "`` x", Struck: true, Line: 2}, "f.md"); err != nil {
		t.Fatalf("struck item should be skipped, got %v", err)
	}
	if err := checkItemNames(item{Text: "`a` is `b`", Line: 2}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err := checkItemNames(item{Text: "`a  b` is required", Line: 7}, "f.md")
	if err == nil || !strings.HasPrefix(err.Error(), "f.md:7: invalid name \"a  b\": consecutive spaces") {
		t.Fatalf("expected a line-7 name error, got %v", err)
	}
}
