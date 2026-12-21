//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParsePatElemKo — a kind letter or a keyword slot, with an optional :capture and a ?/*/+ suffix
package ko

import (
	"fmt"
	"testing"
)

func TestParsePatElemKo(t *testing.T) {
	cases := map[string]string{
		"N:a":        "k 1 a [] 0",
		"한_번만/한번만:o": "w 0 o [[한 번만] [한번만]] 0",
		"N?":         "? 0  [] 1",
		"W*":         "* 0  [] 1",
		"D+":         "s 0  [] 2",
		"?":          "w 0  [[?]] 0",
	}
	for in, want := range cases {
		p := parsePatElemKo(in)
		if got := fmt.Sprintf("%c %d %s %v %d", p.Op, p.Kind, p.Cap, p.Words, len(p.Subs)); got != want {
			t.Errorf("parsePatElemKo(%q) = %q, want %q", in, got, want)
		}
	}
}
