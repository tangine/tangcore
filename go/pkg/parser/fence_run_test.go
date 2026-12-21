//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceRun — fence runs of backticks or tildes with the rest of the line; non-runs rejected
package parser

import "testing"

func TestFenceRun(t *testing.T) {
	ch, n, rest, ok := fenceRun("  ````go")
	if !ok || ch != '`' || n != 4 || rest != "go" {
		t.Fatalf("unexpected run %c %d %q %v", ch, n, rest, ok)
	}
	for _, line := range []string{"    ```", "``", "abc", "~~x", ""} {
		if _, _, _, ok := fenceRun(line); ok {
			t.Errorf("fenceRun(%q) should not be a run", line)
		}
	}
}
