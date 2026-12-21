//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestAsciiDigitsLenKo — leading ASCII digit run length
package ko

import (
	"testing"
)

func TestAsciiDigitsLenKo(t *testing.T) {
	cases := map[string]int{"": 0, "x1": 0, "12": 2, "1) a": 1, "007.": 3, "٣": 0}
	for in, want := range cases {
		if got := asciiDigitsLenKo(in); got != want {
			t.Errorf("asciiDigitsLenKo(%q) = %d, want %d", in, got, want)
		}
	}
}
