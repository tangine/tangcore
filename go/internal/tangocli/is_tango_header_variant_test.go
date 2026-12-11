//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestIsTangoHeaderVariant — isTangoHeaderVariant flags `#…tango:` spellings and nothing else
package tangocli

import "testing"

func TestIsTangoHeaderVariant(t *testing.T) {
	cases := map[string]bool{
		"##tango:Subject": true, "### tango:Subject": true, "# tango:x": true,
		"## Tango:Subject": true, "##  tango:Subject": true, "## tango :Subject": true,
		"tango:Subject": false, "#2 note": false, "#tag": false, "## tangle: x": false,
		"## tan": false, "## tango overview": false,
	}
	for in, want := range cases {
		if got := isTangoHeaderVariant(in); got != want {
			t.Errorf("isTangoHeaderVariant(%q) = %v, want %v", in, got, want)
		}
	}
}
