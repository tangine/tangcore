//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseCtxRef — one- and two-level ctx references, and the wrong-word, malformed, empty-key, and too-deep errors
package parser

import "testing"

// TestParseCtxRef checks that parseCtxRef reads ctx["key"] and ctx["key"]["sub"]
// and returns the rest, and rejects the KO spelling 맥락[...], a missing quote or
// bracket, an empty key at either level, and a third level.
func TestParseCtxRef(t *testing.T) {
	ok := []struct{ in, key, sub, rest string }{
		{" ctx[\"list\"], x", "list", "", ", x"},
		{"ctx[\"user\"][\"id\"] as", "user", "id", " as"},
	}
	for _, c := range ok {
		key, sub, rest, err := parseCtxRef(c.in, 1, "t.md")
		if err != nil || key != c.key || sub != c.sub || rest != c.rest {
			t.Errorf("%q = %q, %q, %q, %v", c.in, key, sub, rest, err)
		}
	}
	for _, in := range []string{
		"맥락[\"list\"]", "ctx[list]", "ctx[\"list\"", "ctx [\"list\"]", "ctx[\"\"]", "ctx[\"a\"][\"\"]",
		"ctx[\"a\"][b]", "ctx[\"a\"][\"b\"][\"c\"]",
	} {
		if _, _, _, err := parseCtxRef(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
