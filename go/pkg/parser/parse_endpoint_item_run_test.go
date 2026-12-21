//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseEndpointItem_Run — tests parseEndpointItem for the run/check rejection, unrecognized statement, and do/unless success branches
package parser

import (
	"strings"
	"testing"
)

func TestParseEndpointItem_Run(t *testing.T) {
	t.Run("RunCheckRejected", func(t *testing.T) {
		for _, text := range []string{"run `case1`", "check `case2`", "run notbacktick"} {
			it := item{
				Text: "provides `x`",
				Line: 9,
				Children: []item{
					{Text: text, Ordered: true, Number: 1, Line: 10},
				},
			}
			_, err := parseEndpointItem(it, "test.md")
			if err == nil || !strings.Contains(err.Error(), `test.md:10: provides "x": run/check statements are not accepted in a body`) {
				t.Errorf("%q: expected the run/check rejection, got %v", text, err)
			}
		}
	})

	t.Run("Unrecognized", func(t *testing.T) {
		it := item{
			Text: "provides `x`",
			Line: 11,
			Children: []item{
				{Text: "unrecognized child statement", Ordered: true, Number: 1, Line: 12},
			},
		}
		_, err := parseEndpointItem(it, "test.md")
		if err == nil {
			t.Fatal("expected an error for an unrecognized statement")
		}
		if !strings.Contains(err.Error(), `provides "x": unrecognized statement`) {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("DoSuccess", func(t *testing.T) {
		it := item{
			Text: "provides `x`",
			Line: 13,
			Children: []item{
				{Text: "do `f` when `case1`", Ordered: true, Number: 1, Line: 14},
				{Text: "do `g` unless `case1`", Ordered: true, Number: 2, Line: 15},
			},
		}
		ep, err := parseEndpointItem(it, "test.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ep.Execs) != 2 || ep.Execs[0].Node != "case1" || ep.Execs[0].Unless || !ep.Execs[1].Unless {
			t.Fatalf("expected Execs [when case1, unless case1], got %+v", ep.Execs)
		}
		if len(ep.Runs) != 0 || len(ep.Checks) != 0 {
			t.Fatalf("expected empty Runs/Checks, got %+v / %+v", ep.Runs, ep.Checks)
		}
	})
}
