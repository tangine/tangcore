//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestValidateIntervals — every intervals: garbage, negative and zero are errors, durations pass, 7:00 passes with a Lint warning
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateIntervals pins B8: Validate rejects an `every` interval gen
// cannot schedule (`banana`, `30 bananas`, `-5s`, `0s`, a misspelled until
// swallowed into the interval) and accepts gen's duration forms; a time of
// day passes Validate but draws the Lint warning. The parser already rejects
// an interval without the shape of one (`banana`, `30 bananas`, `-5s`), so
// the document is parsed with `30s` and the interval set on the AST — the
// path a .geul stream or a hand-built AST takes.
func TestValidateIntervals(t *testing.T) {
	cases := []struct{ iv, want string }{
		{"30s", ""},
		{"1hour", ""},
		{"2hours", ""},
		{"1h30m", ""},
		{"500ms", ""},
		{"7:00", ""},
		{"23:59", ""},
		{"banana", "every interval \"banana\" is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)"},
		{"30 bananas", "every interval \"30 bananas\" is neither"},
		{"30s untill `c`", "every interval \"30s untill `c`\" is neither"},
		{"24:00", "every interval \"24:00\" is neither"},
		{"-5s", "every interval \"-5s\" must be positive"},
		{"0s", "every interval \"0s\" must be positive"},
	}
	for _, tc := range cases {
		src := "## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:See\n- see `m` from `x/m`\n\n## tangdown:Cases\n- in case of `c`\n" +
			"  1. `a` is a general rule using `m`.`isA`\n\n## tangdown:Internal\n- every 30s\n  1. do `m`.`act` once when `c`\n"
		doc, err := parser.ParseSource(src, "iv.md")
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		doc.Internals[0].Interval = tc.iv
		err = Validate(doc)
		if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), "iv.md:12: tangdown:Internal: "+tc.want)) {
			t.Errorf("every %s: Validate = %v, want %q", tc.iv, err, tc.want)
		}
	}
}
