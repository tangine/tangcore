//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseEndpointItem — tests parseEndpointItem for header parsing errors and the no-children/require branches and the numbered-body check
package parser

import (
	"strings"
	"testing"
)

func TestParseEndpointItem(t *testing.T) {
	t.Run("NoProvides", func(t *testing.T) {
		it := item{Text: "gives `x`", Line: 1}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error for missing 'provides'")
		}
		if !strings.Contains(err.Error(), "expected 'provides `name`'") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("NoBacktickName", func(t *testing.T) {
		it := item{Text: "provides x", Line: 2}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error for missing backtick-quoted endpoint name")
		}
		if !strings.Contains(err.Error(), "expected backtick-quoted endpoint name") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("TrailingText", func(t *testing.T) {
		it := item{Text: "provides `x` extra", Line: 3}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error for trailing text")
		}
		if !strings.Contains(err.Error(), "unexpected trailing text") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("NoChildren", func(t *testing.T) {
		it := item{Text: "provides `x`", Line: 4}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil || !strings.Contains(err.Error(), "test.md:4: provides `x` needs at least one nested item") {
			t.Fatalf("expected an empty-body error at line 4, got %v", err)
		}
	})

	t.Run("RequireError", func(t *testing.T) {
		it := item{
			Text: "provides `x`",
			Line: 5,
			Children: []item{
				{Text: "`f` is required extra", Ordered: true, Number: 1, Line: 6},
			},
		}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error from parseRequireItem")
		}
		if !strings.Contains(err.Error(), "unexpected trailing text") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("RequireSuccess", func(t *testing.T) {
		it := item{
			Text: "provides `x`",
			Line: 7,
			Children: []item{
				{Text: "`f` is required", Ordered: true, Number: 1, Line: 8},
			},
		}
		ep, err := parseEndpointItem(it, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ep.Requires) != 1 || ep.Requires[0].Field != "f" {
			t.Fatalf("expected one require for field f, got %+v", ep.Requires)
		}
	})

	t.Run("UnorderedChild", func(t *testing.T) {
		_, err := parseEndpointItem(item{
			Text: "provides `x`",
			Line: 20,
			Children: []item{
				{Text: "`f` is required", Line: 21},
			},
		}, "test.md")
		if err == nil || !strings.Contains(err.Error(), "test.md:21: provides body item \"`f` is required\" must be a numbered list item") {
			t.Fatalf("expected the numbered-body error, got %v", err)
		}
	})
}
