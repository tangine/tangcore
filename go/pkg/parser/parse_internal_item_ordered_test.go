//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseInternalItem_Ordered — a `- ` internal body item is a numbered-body error
package parser

import (
	"strings"
	"testing"
)

func TestParseInternalItem_Ordered(t *testing.T) {
	t.Run("UnorderedChild", func(t *testing.T) {
		_, err := parseInternalItem(item{
			Text: "on start",
			Line: 20,
			Children: []item{
				{Text: "run `case1`", Line: 21},
			},
		}, "test.md")
		if err == nil || !strings.Contains(err.Error(), "test.md:21: internal body item \"run `case1`\" must be a numbered list item") {
			t.Fatalf("expected the numbered-body error, got %v", err)
		}
	})
}
