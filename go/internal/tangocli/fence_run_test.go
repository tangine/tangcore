//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestFenceRun — fenceRun returns a leading run of 3+ backticks or tildes, else ""
package tangocli

import "testing"

func TestFenceRun(t *testing.T) {
	cases := map[string]string{"": "", "abc": "", "``x": "", "```go": "```", "~~~~ ": "~~~~", "~~`": ""}
	for in, want := range cases {
		if got := fenceRun(in); got != want {
			t.Errorf("fenceRun(%q) = %q, want %q", in, got, want)
		}
	}
}
