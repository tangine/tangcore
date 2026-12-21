//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestIsTangdownHeaderVariant — isTangdownHeaderVariant flags `#…tangdown:` spellings and nothing else
package check

import "testing"

func TestIsTangdownHeaderVariant(t *testing.T) {
	cases := map[string]bool{
		"##tangdown:Subject": true, "### tangdown:Subject": true, "# tangdown:x": true,
		"## Tangdown:Subject": true, "##  tangdown:Subject": true, "## tangdown :Subject": true,
		"tangdown:Subject": false, "#2 note": false, "#tag": false, "## tangle: x": false,
		"## tan": false, "## tangdown overview": false,
	}
	for in, want := range cases {
		if got := isTangdownHeaderVariant(in); got != want {
			t.Errorf("isTangdownHeaderVariant(%q) = %v, want %v", in, got, want)
		}
	}
}
