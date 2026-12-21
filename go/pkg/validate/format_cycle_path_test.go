//ff:func feature=tangdown type=util control=sequence
//ff:what TestFormatCyclePath — names quoted and joined by arrows
package validate

import "testing"

func TestFormatCyclePath(t *testing.T) {
	if got, want := formatCyclePath([]string{"can a", "b", "can a"}), `"can a" -> "b" -> "can a"`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got := formatCyclePath(nil); got != "" {
		t.Fatalf("empty: %q", got)
	}
}
