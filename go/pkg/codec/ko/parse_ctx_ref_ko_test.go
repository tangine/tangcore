//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseCtxRefKo — one- and two-level 맥락 references, and the wrong-word, malformed, empty-key, and too-deep errors
package ko

import "testing"

// TestParseCtxRefKo checks that parseCtxRefKo reads 맥락["key"] and 맥락["key"]["sub"]
// and returns the rest, and rejects the EN spelling ctx[...], a missing quote or
// bracket, an empty key at either level, and a third level.
func TestParseCtxRefKo(t *testing.T) {
	ok := []struct{ in, key, sub, rest string }{
		{" 맥락[\"list\"], x", "list", "", ", x"},
		{"맥락[\"user\"][\"id\"] as", "user", "id", " as"},
	}
	for _, c := range ok {
		key, sub, rest, err := parseCtxRefKo(c.in, 1, "t.md")
		if err != nil || key != c.key || sub != c.sub || rest != c.rest {
			t.Errorf("%q = %q, %q, %q, %v", c.in, key, sub, rest, err)
		}
	}
	for _, in := range []string{
		"ctx[\"list\"]", "맥락[list]", "맥락[\"list\"", "맥락 [\"list\"]", "맥락[\"\"]", "맥락[\"a\"][\"\"]",
		"맥락[\"a\"][b]", "맥락[\"a\"][\"b\"][\"c\"]",
	} {
		if _, _, _, err := parseCtxRefKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
