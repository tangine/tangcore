//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCanonicalIntervalKo — canonical interval spellings (H:MM, digit-led ASCII unit) versus Korean units
package ko

import (
	"testing"
)

func TestCanonicalIntervalKo(t *testing.T) {
	cases := map[string]bool{
		"1:30": true, "09:05": true, "123:30": false, "1:3": false, "x:30": false,
		"": false, "a1": false, "30s": true, "1.5h": true, "5M": true, "30초": false, "30-s": false,
	}
	for in, want := range cases {
		if got := canonicalIntervalKo(in); got != want {
			t.Errorf("canonicalIntervalKo(%q) = %v, want %v", in, got, want)
		}
	}
}
