//ff:func feature=tangdown type=parser control=sequence
//ff:what TestEntriesFromLines — tests entriesFromLines for blank-line skip, item append, indent tracking, and unreadable-line errors
package parser

import (
	"strings"
	"testing"
)

func TestEntriesFromLines(t *testing.T) {
	t.Run("SkipsBlankLines", func(t *testing.T) {
		lines := []string{"- a", "   ", "- b"}
		entries, errs := entriesFromLines(lines, 10, "f.md")
		if len(entries) != 2 || len(errs) != 0 {
			t.Fatalf("expected 2 entries and no errors, got %+v %v", entries, errs)
		}
		if entries[0].Text != "- a" || entries[0].Line != 10 {
			t.Fatalf("expected first entry {- a, line 10}, got %+v", entries[0])
		}
		if entries[1].Text != "- b" || entries[1].Line != 12 {
			t.Fatalf("expected second entry {- b, line 12}, got %+v", entries[1])
		}
	})

	t.Run("AllBlank", func(t *testing.T) {
		entries, errs := entriesFromLines([]string{"", "   ", "\t"}, 1, "f.md")
		if len(entries) != 0 || len(errs) != 0 {
			t.Fatalf("expected nothing for all-blank lines, got %+v %v", entries, errs)
		}
	})

	t.Run("IndentTracked", func(t *testing.T) {
		entries, _ := entriesFromLines([]string{"  - indented"}, 5, "f.md")
		if len(entries) != 1 || entries[0].Indent != 2 || entries[0].Text != "- indented" {
			t.Fatalf("expected one entry {2, - indented}, got %+v", entries)
		}
	})

	t.Run("UnreadableLinesReported", func(t *testing.T) {
		lines := []string{"- a", "plain text", "* star"}
		entries, errs := entriesFromLines(lines, 3, "f.md")
		if len(entries) != 1 || len(errs) != 2 {
			t.Fatalf("expected 1 entry and 2 errors, got %+v %v", entries, errs)
		}
		if !strings.HasPrefix(errs[0].Error(), "f.md:4: unreadable line") || !strings.HasPrefix(errs[1].Error(), "f.md:5: unreadable line") {
			t.Fatalf("unexpected errors: %v", errs)
		}
	})
}
