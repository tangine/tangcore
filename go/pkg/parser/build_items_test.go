//ff:func feature=tangdown type=parser control=sequence
//ff:what TestBuildItems — tests buildItems for empty input, nested children, ordered items, struck items, and mismatched-indent error
package parser

import (
	"strings"
	"testing"
)

func TestBuildItems(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		if items, _ := buildItems(nil, "f.md"); items != nil {
			t.Fatalf("expected nil for empty entries, got %+v", items)
		}
	})

	t.Run("NestedChildren", func(t *testing.T) {
		entries := []lineEntry{
			{Indent: 0, Text: "- parent", Line: 1},
			{Indent: 2, Text: "- child", Line: 2},
			{Indent: 0, Text: "- sibling", Line: 3},
		}
		items, _ := buildItems(entries, "f.md")
		if len(items) != 2 {
			t.Fatalf("expected 2 top-level items, got %+v", items)
		}
		if items[0].Text != "parent" {
			t.Fatalf("expected first item text 'parent', got %q", items[0].Text)
		}
		if len(items[0].Children) != 1 || items[0].Children[0].Text != "child" {
			t.Fatalf("expected parent to have one child 'child', got %+v", items[0].Children)
		}
		if items[1].Text != "sibling" {
			t.Fatalf("expected second item text 'sibling', got %q", items[1].Text)
		}
	})

	t.Run("OrderedItem", func(t *testing.T) {
		entries := []lineEntry{
			{Indent: 0, Text: "1. first", Line: 1},
		}
		items, _ := buildItems(entries, "f.md")
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %+v", items)
		}
		if !items[0].Ordered || items[0].Number != 1 || items[0].Text != "first" {
			t.Fatalf("expected ordered item {1, first}, got %+v", items[0])
		}
	})

	t.Run("StruckItem", func(t *testing.T) {
		entries := []lineEntry{
			{Indent: 0, Text: "- ~~ignored~~", Line: 1},
		}
		items, _ := buildItems(entries, "f.md")
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %+v", items)
		}
		if !items[0].Struck || items[0].Text != "ignored" {
			t.Fatalf("expected struck item with text 'ignored', got %+v", items[0])
		}
	})

	t.Run("MismatchedIndentReported", func(t *testing.T) {
		entries := []lineEntry{
			{Indent: 2, Text: "- a", Line: 1},
			{Indent: 0, Text: "- b", Line: 2},
			{Indent: 4, Text: "- b child", Line: 3},
			{Indent: 2, Text: "- c", Line: 4},
		}
		items, errs := buildItems(entries, "f.md")
		if len(items) != 2 || items[0].Text != "a" || items[1].Text != "c" {
			t.Fatalf("expected items a and c, got %+v", items)
		}
		if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), "f.md:2: list item indented 0") {
			t.Fatalf("expected one error at line 2, got %v", errs)
		}
	})

	t.Run("BadNameReported", func(t *testing.T) {
		items, errs := buildItems([]lineEntry{{Indent: 0, Text: "- `` is required", Line: 6}}, "f.md")
		if len(items) != 1 || len(errs) != 1 || errorLine(errs[0]) != 6 {
			t.Fatalf("expected the item and one name error at line 6, got %+v %v", items, errs)
		}
	})
}
