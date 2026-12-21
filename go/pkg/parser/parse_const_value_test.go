//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseConstValue — tests parseConstValue for no-ref, bad-ref, trailing-text, and success branches
package parser

import (
	"strings"
	"testing"
)

func TestParseConstValue(t *testing.T) {
	t.Run("NoAs", func(t *testing.T) {
		value, ref, err := parseConstValue("  650  ", "test.md", textAt{line: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ref != nil {
			t.Fatalf("expected nil ref, got %v", ref)
		}
		if value != "650" {
			t.Fatalf("expected value=650, got %q", value)
		}
	})

	t.Run("QuotedString", func(t *testing.T) {
		value, ref, err := parseConstValue(`  "go build ./..."  `, "test.md", textAt{line: 1})
		if err != nil || ref != nil || value != "go build ./..." {
			t.Fatalf("got value=%q ref=%v err=%v", value, ref, err)
		}
	})

	t.Run("QuotedStringWithRef", func(t *testing.T) {
		value, ref, err := parseConstValue("\"./work\" as `config`.`Path`", "test.md", textAt{line: 1})
		if err != nil || value != "./work" || ref == nil {
			t.Fatalf("got value=%q ref=%v err=%v", value, ref, err)
		}
	})

	t.Run("UnmatchedQuoteIsLiteralError", func(t *testing.T) {
		_, _, err := parseConstValue(`"unfinished`, "test.md", textAt{line: 1})
		if err == nil || !strings.Contains(err.Error(), "unclosed quoted literal") {
			t.Fatalf("got err=%v, want an unclosed quoted literal error", err)
		}
	})

	t.Run("BadRef", func(t *testing.T) {
		_, ref, err := parseConstValue("650 as `credit", "test.md", textAt{line: 2})
		if err == nil {
			t.Fatal("expected an error for an unterminated ref")
		}
		if ref != nil {
			t.Fatalf("expected nil ref, got %v", ref)
		}
		if !strings.Contains(err.Error(), "expected reference after 'as'") {
			t.Errorf("expected 'expected reference after as' error, got %v", err)
		}
	})

	t.Run("TrailingText", func(t *testing.T) {
		_, ref, err := parseConstValue("650 as `credit`.`Threshold` extra", "test.md", textAt{line: 3})
		if err == nil {
			t.Fatal("expected an error for trailing text")
		}
		if ref != nil {
			t.Fatalf("expected nil ref, got %v", ref)
		}
		if !strings.Contains(err.Error(), "unexpected trailing text") {
			t.Errorf("expected 'unexpected trailing text' error, got %v", err)
		}
	})

	t.Run("Success", func(t *testing.T) {
		value, ref, err := parseConstValue("650 as `credit`.`Threshold`", "test.md", textAt{line: 4})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if value != "650" {
			t.Fatalf("expected value=650, got %q", value)
		}
		if ref == nil {
			t.Fatal("expected a non-nil ref")
		}
		if ref.Alias != "credit" || ref.Name != "Threshold" {
			t.Errorf("expected ref={Alias:credit Name:Threshold}, got %+v", ref)
		}
	})
}
