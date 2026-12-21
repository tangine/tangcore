//ff:func feature=tangdown type=parser control=sequence
//ff:what TestHasBareWord — a keyword counts only as a bare word, not inside a name
package parser

import "testing"

// TestHasBareWord covers both outcomes of hasBareWord.
func TestHasBareWord(t *testing.T) {
	if !hasBareWord("x means y", []string{"means"}) {
		t.Error("bare means: want true")
	}
	if hasBareWord("x `means` y", []string{"means"}) {
		t.Error("means inside a name: want false")
	}
}
