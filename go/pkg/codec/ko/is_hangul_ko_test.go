//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsHangulKo — syllables, jamo, and compatibility jamo versus other runes
package ko

import (
	"testing"
)

func TestIsHangulKo(t *testing.T) {
	cases := map[rune]bool{'가': true, '힣': true, 'ᄀ': true, 'ㄱ': true, 'a': false, '1': false, '漢': false}
	for in, want := range cases {
		if got := isHangulKo(in); got != want {
			t.Errorf("isHangulKo(%q) = %v, want %v", in, got, want)
		}
	}
}
