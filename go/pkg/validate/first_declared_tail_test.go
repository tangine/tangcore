//ff:func feature=tangdown type=util control=sequence
//ff:what TestFirstDeclaredTail — tail for a known line, nothing for line 0
package validate

import "testing"

func TestFirstDeclaredTail(t *testing.T) {
	if got := firstDeclaredTail(4); got != " (first declared at line 4)" {
		t.Fatalf("got %q", got)
	}
	if got := firstDeclaredTail(0); got != "" {
		t.Fatalf("got %q", got)
	}
}
