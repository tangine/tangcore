//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseInternalItem — tests parseInternalItem for head errors, an empty body, rejected children and do children
package parser

import (
	"strings"
	"testing"
)

func TestParseInternalItem(t *testing.T) {
	t.Run("HeadError", func(t *testing.T) {
		it := item{Text: "bogus head", Line: 1}
		_, err := parseInternalItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error from parseInternalHead")
		}
		if !strings.Contains(err.Error(), "expected 'on <event>' or 'every <interval>'") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("NoChildren", func(t *testing.T) {
		it := item{Text: "on start", Line: 2}
		_, err := parseInternalItem(it, "test.md")
		if err == nil || !strings.Contains(err.Error(), "test.md:2: \"on start\" needs at least one nested do statement") {
			t.Fatalf("expected an empty-body error at line 2, got %v", err)
		}
	})

	t.Run("ChildRunRejected", func(t *testing.T) {
		it := item{
			Text: "on start",
			Line: 3,
			Children: []item{
				{Text: "run `case1`", Ordered: true, Number: 1, Line: 4},
			},
		}
		_, err := parseInternalItem(it, "test.md")
		if err == nil || !strings.Contains(err.Error(), "test.md:4: internal line 3: run/check statements are not accepted in a body") {
			t.Fatalf("expected the run/check rejection, got %v", err)
		}
	})

	t.Run("ChildUnrecognized", func(t *testing.T) {
		it := item{
			Text: "on start",
			Line: 5,
			Children: []item{
				{Text: "unrecognized child statement", Ordered: true, Number: 1, Line: 6},
			},
		}
		_, err := parseInternalItem(it, "test.md")
		if err == nil || !strings.Contains(err.Error(), "internal line 5: unrecognized statement") {
			t.Fatalf("expected an unrecognized statement error, got %v", err)
		}
	})

	t.Run("ChildUnordered", func(t *testing.T) {
		it := item{
			Text: "on start",
			Line: 7,
			Children: []item{
				{Text: "do `f`", Line: 8},
			},
		}
		_, err := parseInternalItem(it, "test.md")
		if err == nil || !strings.Contains(err.Error(), "must be a numbered list item") {
			t.Fatalf("expected the ordered-body error, got %v", err)
		}
	})

	t.Run("ChildDo", func(t *testing.T) {
		it := item{
			Text: "on start",
			Line: 9,
			Children: []item{
				{Text: "do `f` when `case1`", Ordered: true, Number: 1, Line: 10},
				{Text: "do `g` unless `case2`", Ordered: true, Number: 2, Line: 11},
				{Text: "do `h` once", Ordered: true, Number: 3, Line: 12},
			},
		}
		in, err := parseInternalItem(it, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(in.Execs) != 3 || in.Execs[0].Node != "case1" || !in.Execs[1].Unless || in.Execs[2].Node != "" || !in.Execs[2].Once {
			t.Fatalf("unexpected Execs %+v", in.Execs)
		}
		if len(in.Runs) != 0 || len(in.Checks) != 0 {
			t.Fatalf("expected empty Runs/Checks, got %+v / %+v", in.Runs, in.Checks)
		}
	})
}
