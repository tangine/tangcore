//ff:func feature=tangdown type=parser control=sequence
//ff:what TestHasFinalKo — only a word token equal to one of the finals counts
package ko

import "testing"

// TestHasFinalKo covers every branch of hasFinalKo.
func TestHasFinalKo(t *testing.T) {
	finals := []string{"이다"}
	if !hasFinalKo([]tokKo{{Kind: tkNameKo, Text: "이다"}, {Kind: tkWordKo, Text: "이다"}}, finals) {
		t.Error("word 이다: want true")
	}
	if hasFinalKo([]tokKo{{Kind: tkNameKo, Text: "이다"}, {Kind: tkWordKo, Text: "한다"}}, finals) {
		t.Error("no final word: want false")
	}
}
