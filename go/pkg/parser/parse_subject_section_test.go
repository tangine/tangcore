//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseSubjectSection — tests parseSubjectSection for parseItems errors, empty items, keyword/backtick/trailing/success branches
package parser

import (
	"strings"
	"testing"
)

func TestParseSubjectSection(t *testing.T) {
	t.Run("ParseItemsError", func(t *testing.T) {
		sec := section{Lines: []string{"1. this document is `t`", "3. extra"}, LineOffset: 1}
		_, err := parseSubjectSection(sec, "test.md")
		if err == nil {
			t.Fatal("expected an error for misnumbered ordered list items")
		}
	})

	t.Run("NoItems", func(t *testing.T) {
		sec := section{Lines: nil, LineOffset: 1, HeaderLine: 1}
		_, err := parseSubjectSection(sec, "test.md")
		if err == nil {
			t.Fatal("expected an error for an empty section")
		}
		if !strings.Contains(err.Error(), "tangdown:Subject requires 'this document is `name` of `package`'") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("NoKeyword", func(t *testing.T) {
		sec := section{Lines: []string{"- this thing is `t`"}, LineOffset: 1}
		_, err := parseSubjectSection(sec, "test.md")
		if err == nil {
			t.Fatal("expected an error for missing keyword")
		}
		if !strings.Contains(err.Error(), "expected 'this document is `name` of `package`'") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("NoBacktick", func(t *testing.T) {
		sec := section{Lines: []string{"- this document is t"}, LineOffset: 1}
		_, err := parseSubjectSection(sec, "test.md")
		if err == nil {
			t.Fatal("expected an error for missing backtick-quoted name")
		}
		if !strings.Contains(err.Error(), "expected backtick-quoted document name") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("TrailingText", func(t *testing.T) {
		sec := section{Lines: []string{"- this document is `t` of `p` extra"}, LineOffset: 1}
		_, err := parseSubjectSection(sec, "test.md")
		if err == nil {
			t.Fatal("expected an error for trailing text")
		}
		if !strings.Contains(err.Error(), "unexpected trailing text") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("Success", func(t *testing.T) {
		sec := section{Lines: []string{"- this document is `t` of `p`"}, LineOffset: 1}
		d, err := parseSubjectSection(sec, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Subject != "t" || d.Package != "p" || d.SubjectSpan.Line != 1 || d.SubjectSpan.Col != 3 {
			t.Errorf("expected t of p at 1:3, got %q of %q at %+v", d.Subject, d.Package, d.SubjectSpan)
		}
	})
}
