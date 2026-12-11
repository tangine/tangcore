//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMalformedHeader — tests malformedHeader over the tango header variants and ordinary lines
package scan

import "testing"

func TestMalformedHeader(t *testing.T) {
	cases := map[string]bool{
		"## tango:Subject":       false,
		"## tango:주제":            false,
		"  ## tango:Cases":       false,
		"##tango:Subject":        true,
		"### tango:Subject":      true,
		"# tango:Subject":        true,
		"## Tango:Subject":       true,
		"##  tango:Subject":      true,
		"## tango :Subject":      true,
		"## tango:":              true,
		"## TANGO:주제":            true,
		"## Rules (tango:Rules)": false,
		"## tangled":             false,
		"## tango notes":         false,
		"- `x` 는 필수다":            false,
		"#tag":                   false,
	}
	for in, want := range cases {
		if got := malformedHeader(in); got != want {
			t.Errorf("malformedHeader(%q) = %v, want %v", in, got, want)
		}
	}
}
