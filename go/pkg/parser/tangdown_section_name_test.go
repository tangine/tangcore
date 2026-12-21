//ff:func feature=tangdown type=parser control=sequence
//ff:what TestTangdownSectionName — tests tangdownSectionName for prefix-mismatch, empty-name, and valid-name branches
package parser

import "testing"

func TestTangdownSectionName(t *testing.T) {
	t.Run("NoPrefix", func(t *testing.T) {
		name, ok := tangdownSectionName("## other section")
		if ok {
			t.Fatal("expected no match when prefix does not match")
		}
		if name != "" {
			t.Fatalf("expected empty name, got %q", name)
		}
	})

	t.Run("EmptyName", func(t *testing.T) {
		name, ok := tangdownSectionName("## tangdown:   ")
		if ok {
			t.Fatal("expected no match when name is empty after trimming")
		}
		if name != "" {
			t.Fatalf("expected empty name, got %q", name)
		}
	})

	t.Run("Valid", func(t *testing.T) {
		name, ok := tangdownSectionName("  ## tangdown: rules  ")
		if !ok {
			t.Fatal("expected match")
		}
		if name != "rules" {
			t.Fatalf("expected name=%q, got %q", "rules", name)
		}
	})

	t.Run("NotLevelTwo", func(t *testing.T) {
		if _, ok := tangdownSectionName("### tangdown:Cases"); ok {
			t.Fatal("expected a level-3 heading to be rejected")
		}
	})
}
