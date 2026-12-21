//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestHeadingLevel — ATX heading levels, indentation limit, missing space, and over-long runs
package parser

import "testing"

func TestHeadingLevel(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"# a", 1}, {"###### a", 6}, {"####### a", 0}, {"##", 2}, {"##\tx", 2},
		{"   ## a", 2}, {"    ## a", 0}, {"#2 note", 0}, {"text", 0}, {"", 0},
	} {
		if got := headingLevel(tc.in); got != tc.want {
			t.Errorf("headingLevel(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
