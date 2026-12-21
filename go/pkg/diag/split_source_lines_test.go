//ff:func feature=tangdown type=util control=sequence
//ff:what TestSplitSourceLines — lines lose their "\n" and a "\r" before it; a trailing newline leaves an empty last line
package diag

import (
	"reflect"
	"testing"
)

func TestSplitSourceLines(t *testing.T) {
	got := splitSourceLines([]byte("a\r\nb\nc\r\n"))
	if want := []string{"a", "b", "c", ""}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
