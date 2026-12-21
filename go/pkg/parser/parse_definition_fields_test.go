//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseDefinitionFields — tests parseDefinitionFields for empty input, all-success accumulation, and error collection across fields
package parser

import (
	"strings"
	"testing"
)

func TestParseDefinitionFields(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		fields, err := parseDefinitionFields(nil, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(fields) != 0 {
			t.Fatalf("expected no fields, got %+v", fields)
		}
	})

	t.Run("Success", func(t *testing.T) {
		children := []item{
			{Text: "has `name` as String", Line: 1},
			{Text: "has `age` as Int", Line: 2},
		}
		fields, err := parseDefinitionFields(children, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(fields) != 2 || fields[0].Name != "name" || fields[1].Name != "age" {
			t.Fatalf("expected fields [name, age], got %+v", fields)
		}
	})

	t.Run("ErrorsCollected", func(t *testing.T) {
		children := []item{
			{Text: "has `name` as String", Line: 1},
			{Text: "bogus field", Line: 2},
			{Text: "has `age` as Int", Line: 3},
			{Text: "another bogus", Line: 4},
		}
		_, err := parseDefinitionFields(children, "test.md")
		if err == nil {
			t.Fatal("expected an error for the malformed field items")
		}
		lines := strings.Split(err.Error(), "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "test.md:2: ") || !strings.HasPrefix(lines[1], "test.md:4: ") {
			t.Fatalf("expected errors at lines 2 and 4, got %v", err)
		}
	})
}
