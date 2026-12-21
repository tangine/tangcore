//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestStreamRegressions — encode→Save→Load keeps the parser AST for chains and blank-split cases (en/ko)
package tangeul

import (
	"encoding/json"
	"testing"
)

// TestStreamRegressions pins .geul round trips that used to lose structure:
// a supersede priority chain kept only its first expanded edge (B1), and a
// case statement after a blank line or prose inside the case fell out of the
// case (B2), and edges written before their nodes lost the node names. Each row encodes with the named codec, saves, loads and requires
// the loaded AST to equal the parser AST up to Line.
func TestStreamRegressions(t *testing.T) {
	const enHead = "## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:See\n- see `s` from `a/s`\n\n## tangdown:Cases\n- in case of `c`\n"
	const koHead = "## tangdown:주제\n- 이 문서는 `p` 의 `x` 이다\n\n## tangdown:참조\n- `s` 는 `a/s` 에서 참조한다\n\n## tangdown:사안\n- `c` 의 경우에\n"
	const enNodes = "  1. `a` is a general rule using `s`.`a`\n  2. `b` is a general rule using `s`.`b`\n  3. `d` is a general rule using `s`.`d`\n  4. `e` is a general rule using `s`.`e`\n"
	const koNodes = "  1. `a` 는 `s`.`a` 쓰는 일반 규칙이다\n  2. `b` 는 `s`.`b` 쓰는 일반 규칙이다\n  3. `d` 는 `s`.`d` 쓰는 일반 규칙이다\n  4. `e` 는 `s`.`e` 쓰는 일반 규칙이다\n"
	rows := []struct {
		name, locale, src string
	}{
		{"en chain of three", "en", enHead + enNodes + "  5. supersede in order: `a` > `b` > `d`\n"},
		{"ko chain of three", "ko", koHead + koNodes + "  5. `a` > `b` > `d` 순서로 배제한다\n"},
		{"en chain of four then edge", "en", enHead + enNodes + "  5. supersede in order: `a` > `b` > `d` > `e`\n  6. `e` supersedes `a`\n"},
		{"ko chain between edges", "ko", koHead + koNodes + "  5. `e` 면 `a` 배제한다\n  6. `a` > `b` > `d` 순서로 배제한다\n  7. `d` 면 `e` 배제한다\n"},
		{"en two chains", "en", enHead + enNodes + "  5. supersede in order: `a` > `b` > `d`\n  6. supersede in order: `e` > `d` > `b`\n"},
		{"en blank line before node", "en", enHead + "  1. `a` is a general rule using `s`.`a`\n\n  2. `b` is a general rule using `s`.`b`\n"},
		{"en blank line before attack", "en", enHead + "  1. `a` is a general rule using `s`.`a`\n  2. `b` is a counter rule using `s`.`b`\n\n  3. don't `a` when `b`\n"},
		{"en blank line after required", "en", enHead + "  1. `k` is required\n\n  2. `a` is a general rule using `s`.`a`\n  3. `b` is a counter rule using `s`.`b`\n  4. don't `a` when `b`\n"},
		{"en blank then second case", "en", enHead + "  1. `a` is a general rule using `s`.`a`\n\n- in case of `c2`\n  1. `b` is a general rule using `s`.`b`\n\n  2. `d` is a counter rule using `s`.`d`\n  3. don't `b` when `d`\n"},
		{"ko blank line before node and attack", "ko", koHead + "  1. `a` 는 `s`.`a` 쓰는 일반 규칙이다\n\n  2. `b` 는 `s`.`b` 쓰는 반박 규칙이다\n  3. `b` 이면 `a` 무효다\n"},
		{"en edges before their nodes", "en", enHead + "  1. don't `a` when `b`\n  2. `b` supersedes `a`\n  3. supersede in order: `b` > `a` > `d`\n  4. `a` is a general rule using `s`.`a`\n  5. `b` is a counter rule using `s`.`b`\n  6. `d` is a general rule using `s`.`d`\n"},
		{"ko blank line after required", "ko", koHead + "  1. `k` 는 필수다\n\n  2. `a` 는 `s`.`a` 쓰는 일반 규칙이다\n  3. `b` 는 `s`.`b` 쓰는 반박 규칙이다\n  4. `b` 이면 `a` 무효다\n"},
	}
	for _, r := range rows {
		want, got := roundTripCodec(t, r.locale, r.src)
		if !EqualIgnoringLine(want, got) {
			wj, _ := json.Marshal(want.Cases)
			gj, _ := json.Marshal(got.Cases)
			t.Errorf("%s: AST drifted\n got %s\nwant %s", r.name, gj, wj)
		}
	}
}
