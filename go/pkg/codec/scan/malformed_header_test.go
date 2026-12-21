//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMalformedHeader — tests malformedHeader over the tangdown header variants and ordinary lines
package scan

import "testing"

func TestMalformedHeader(t *testing.T) {
	cases := map[string]bool{
		"## tangdown:Subject":       false,
		"## tangdown:주제":            false,
		"  ## tangdown:Cases":       false,
		"##tangdown:Subject":        true,
		"### tangdown:Subject":      true,
		"# tangdown:Subject":        true,
		"## Tangdown:Subject":       true,
		"##  tangdown:Subject":      true,
		"## tangdown :Subject":      true,
		"## tangdown:":              true,
		"## TANGDOWN:주제":            true,
		"## Rules (tangdown:Rules)": false,
		"## tangled":             false,
		"## tangdown notes":         false,
		"- `x` 는 필수다":            false,
		"#tag":                   false,
	}
	for in, want := range cases {
		if got := malformedHeader(in); got != want {
			t.Errorf("malformedHeader(%q) = %v, want %v", in, got, want)
		}
	}
}
