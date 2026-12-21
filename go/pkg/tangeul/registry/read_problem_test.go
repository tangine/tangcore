//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what TestReadProblem — a read is fine after a write, at or after a required line or for a host key; early or unknown reads are problems
package registry

import "testing"

func TestReadProblem(t *testing.T) {
	writes := map[string]int{"w": 3}
	requires := map[string]int{"q": 2}
	host := map[string]bool{"h": true}
	cases := []struct {
		key  string
		n    int
		host map[string]bool
		want string
	}{
		{"w", 4, nil, ""},
		{"w", 3, nil, "before step 3 writes it"},
		{"w", 1, nil, "before step 3 writes it"},
		{"q", 2, nil, ""},
		{"q", 1, host, "but no earlier step writes or requires it and the host does not provide it"},
		{"h", 1, host, ""},
		{"none", 1, nil, ""},
		{"none", 1, host, "but no earlier step writes or requires it and the host does not provide it"},
		{"none", 1, map[string]bool{}, "but no earlier step writes or requires it and the host does not provide it"},
	}
	for _, c := range cases {
		if got := readProblem(c.key, c.n, writes, requires, c.host); got != c.want {
			t.Errorf("readProblem(%q, %d, host %v) = %q, want %q", c.key, c.n, c.host, got, c.want)
		}
	}
}
