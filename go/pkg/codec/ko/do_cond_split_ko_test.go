//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestDoCondSplitKo — condition name/text/rest split, unconditional bodies (no backtick, alias half, blank condition), and a condition missing its ref
package ko

import "testing"

// TestDoCondSplitKo checks each doCondSplitKo outcome: a condition name with
// its 면/아니면/확신 text before 한 번만, '{' or a backtick ref; an unconditional
// body (no leading backtick, a leading `a`.`f` ref, or a bare `F` followed only
// by blanks/particles or by 해서 and an output block) returned whole; and a
// name followed only by text ending
// in 면, split with an empty rest.
func TestDoCondSplitKo(t *testing.T) {
	cases := []struct {
		body, node, cond, rest string
	}{
		{"`X` 면 `F` ", "X", " 면 ", "`F` "},
		{"`X` 이 아니면 한 번만 `F` ", "X", " 이 아니면 ", "한 번만 `F` "},
		{"`X` 확신 75% 이상이면 {a: 1} 로 `F` ", "X", " 확신 75% 이상이면 ", "{a: 1} 로 `F` "},
		{"`X` 면", "X", " 면", ""},
		{"`X` 확신 75% 이상이면", "X", " 확신 75% 이상이면", ""},
		{"한 번만 `F` ", "", "", "한 번만 `F` "},
		{"`a`.`f` ", "", "", "`a`.`f` "},
		{"`F` ", "", "", "`F` "},
		{"`F` 을 ", "", "", "`F` 을 "},
		{"`F` 한 번만", "", "", "`F` 한 번만"},
		{"`F` 해서 맥락[\"k\"] 에 k 을 ", "", "", "`F` 해서 맥락[\"k\"] 에 k 을 "},
		{"`F` 해서 {k: 맥락[\"k\"]} 에 ", "", "", "`F` 해서 {k: 맥락[\"k\"]} 에 "},
		{"`F`해서{k: 맥락[\"k\"]}에", "", "", "`F`해서{k: 맥락[\"k\"]}에"},
		{"`X` 면 `F` 해서 {k: 맥락[\"k\"]} 에 ", "X", " 면 ", "`F` 해서 {k: 맥락[\"k\"]} 에 "},
		{"", "", "", ""},
	}
	for _, c := range cases {
		node, cond, rest := doCondSplitKo(c.body)
		if node != c.node || cond != c.cond || rest != c.rest {
			t.Errorf("doCondSplitKo(%q) = %q, %q, %q; want %q, %q, %q", c.body, node, cond, rest, c.node, c.cond, c.rest)
		}
	}
}
