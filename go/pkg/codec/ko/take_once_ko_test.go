//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeOnceKo — spaced and attached 한 번만, word boundary, and absence
package ko

import "testing"

// TestTakeOnceKo checks that takeOnceKo consumes a leading 한 번만 or 한번만 that
// ends at a word boundary, and leaves other text alone.
func TestTakeOnceKo(t *testing.T) {
	ok := []struct{ in, rest string }{
		{" 한 번만 `F`", " `F`"},
		{"한번만{a: 1} 로", "{a: 1} 로"},
		{"한 번만`F`", "`F`"},
		{"한 번만", ""},
	}
	for _, c := range ok {
		if rest, found := takeOnceKo(c.in); !found || rest != c.rest {
			t.Errorf("%q = %q, %v", c.in, rest, found)
		}
	}
	for _, in := range []string{" `F`", "한 번만에 `F`", "한번"} {
		if _, found := takeOnceKo(in); found {
			t.Errorf("%q: expected not found", in)
		}
	}
}
