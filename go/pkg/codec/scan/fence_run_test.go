//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceRun — fence runs after up to three spaces; four spaces, tabs, and short runs are not fences
package scan

import "testing"

func TestFenceRun(t *testing.T) {
	cases := []struct {
		line, run, rest string
		ok              bool
	}{
		{"```go", "```", "go", true},
		{"   ~~~~", "~~~~", "", true},
		{"    ```", "", "", false},
		{"\t```", "", "", false},
		{"``x", "", "", false},
		{"ab", "", "", false},
		{"- item", "", "", false},
	}
	for _, c := range cases {
		run, rest, ok := fenceRun(c.line)
		if run != c.run || rest != c.rest || ok != c.ok {
			t.Errorf("fenceRun(%q) = %q, %q, %v; want %q, %q, %v", c.line, run, rest, ok, c.run, c.rest, c.ok)
		}
	}
}
