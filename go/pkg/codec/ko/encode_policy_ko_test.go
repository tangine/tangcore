//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEncodePolicyKo — EN-parity structural policy: unread lines, header variants, children, empty bodies, names, gates, collected file:N errors
package ko

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestEncodePolicyKo edits one line-numbered base document per case and checks
// that Encode either succeeds (want nil) or reports every wanted "t.md:N: …"
// fragment, with every reported line carrying a positive line number.
func TestEncodePolicyKo(t *testing.T) {
	base := []string{"",
		"## tangdown:주제",
		"- 이 문서는 `p` 의 `t` 이다",
		"",
		"## tangdown:정의",
		"- `한도` 는 100 을 뜻한다",
		"- `신청인` 은 다음을 뜻한다",
		"  - `연소득` 을 가진다, 타입 Currency",
		"",
		"## tangdown:규칙",
		"- `큰 금액` 은 `f` 쓰는 규칙이다",
		"",
		"## tangdown:사안",
		"- `출금` 의 경우에",
		"  1. `금액` 은 필수다",
		"  2. `큰 금액` 은 일반 규칙이다",
		"",
		"## tangdown:업무",
		"- `이체` 를 한다면",
		"  1. `출금` 면 `f` 한다",
		"",
		"## tangdown:내부",
		"- 매 30초마다",
		"  1. `f` 한다",
	}
	lineRe := regexp.MustCompile(`^t\.md:[1-9][0-9]*: `)
	cases := []struct {
		name string
		set  map[int]string
		want []string
	}{
		{"base ok", nil, nil},
		{"prose line in body", map[int]string{14: "  1. `금액` 은 필수다\n  메모"}, []string{"t.md:15: unreadable line in tangdown section"}},
		{"star marker", map[int]string{14: "  * `금액` 은 필수다"}, []string{"t.md:14: unreadable line in tangdown section"}},
		{"no-space marker", map[int]string{19: "  -`f` 한다"}, []string{"t.md:19: unreadable line in tangdown section"}},
		{"tab marker", map[int]string{19: "  -\t`f` 한다"}, []string{"t.md:19: unreadable line in tangdown section"}},
		{"paren marker", map[int]string{5: "1) `한도` 는 100 을 뜻한다"}, []string{"t.md:5: unreadable line in tangdown section"}},
		{"shallow sibling", map[int]string{15: " 2. `큰 금액` 은 일반 규칙이다"}, []string{"t.md:15: list item indented 1, but its first sibling is indented 2"}},
		{"dedented top", map[int]string{2: "  - 이 문서는 `p` 의 `t` 이다\n- 이 문서는 `p` 의 `u` 이다"}, []string{"t.md:3: list item indented 0, but its first sibling is indented 2"}},
		{"hash line keeps section", map[int]string{14: "#2 메모\n  1. `금액` 은 필수다"}, []string{"t.md:14: unreadable line in tangdown section"}},
		{"header no space", map[int]string{17: "##tangdown:업무"}, []string{"t.md:17: malformed tangdown section header"}},
		{"header h3", map[int]string{17: "### tangdown:업무"}, []string{"t.md:17: malformed tangdown section header"}},
		{"header h1", map[int]string{17: "# tangdown:업무"}, []string{"t.md:17: malformed tangdown section header"}},
		{"header capital", map[int]string{17: "## Tangdown:업무"}, []string{"t.md:17: malformed tangdown section header"}},
		{"header two spaces", map[int]string{17: "##  tangdown:업무"}, []string{"t.md:17: malformed tangdown section header"}},
		{"fenced header ignored", map[int]string{1: "```\n## tangdown:사안\n```\n## tangdown:주제"}, nil},
		{"bom ignored", map[int]string{1: "\ufeff## tangdown:주제"}, nil},
		{"subject child", map[int]string{2: "- 이 문서는 `p` 의 `t` 이다\n  - `x` 는 필수다"}, []string{"t.md:3: unexpected nested item"}},
		{"const child", map[int]string{5: "- `한도` 는 100 을 뜻한다\n  - `a` 를 가진다, 타입 Text"}, []string{"t.md:6: unexpected nested item"}},
		{"field child", map[int]string{7: "  - `연소득` 을 가진다, 타입 Currency\n    - `a` 를 가진다, 타입 Text"}, []string{"t.md:8: unexpected nested item"}},
		{"rule child", map[int]string{10: "- `큰 금액` 은 `f` 쓰는 규칙이다\n  - `금액` 이 5 보다 크면"}, []string{"t.md:11: unexpected nested item"}},
		{"node child", map[int]string{15: "  2. `큰 금액` 은 일반 규칙이다\n    - `a` 는 필수다"}, []string{"t.md:16: unexpected nested item"}},
		{"endpoint do child", map[int]string{19: "  1. `출금` 면 `f` 한다\n    - `x` 진행한다"}, []string{"t.md:20: unexpected nested item"}},
		{"internal do child", map[int]string{23: "  1. `f` 한다\n    - `x` 한다"}, []string{"t.md:24: unexpected nested item"}},
		{"empty struct", map[int]string{7: ""}, []string{"t.md:6: expected a value or nested '`필드` 를 가진다, 타입 T' items"}},
		{"empty endpoint", map[int]string{19: ""}, []string{"t.md:18: \"`이체` 를 한다면\" needs at least one nested item"}},
		{"empty internal", map[int]string{23: ""}, []string{"t.md:22: \"매 30초마다\" needs at least one nested"}},
		{"removed condition rule", map[int]string{10: "- 다음이면 `큰 금액` 이다"}, []string{"t.md:10: the condition rule form"}},
		{"two subjects", map[int]string{2: "- 이 문서는 `p` 의 `t` 이다\n- 이 문서는 `p` 의 `u` 이다"}, []string{"t.md:3: tangdown:주제 takes exactly one item"}},
		{"duplicate section", map[int]string{23: "  1. `f` 한다\n\n## tangdown:내부\n- 매 1분마다\n  1. `f` 한다"}, []string{"t.md:25: duplicate tangdown:내부 section (first declared at line 21)"}},
		{"unknown section", map[int]string{17: "## tangdown:모름"}, []string{"t.md:17: unknown tangdown section: \"모름\""}},
		{"out of order", map[int]string{23: "  1. `f` 한다\n\n## tangdown:참조"}, []string{"t.md:25: tangdown:참조 appears out of order"}},
		{"structure error stops", map[int]string{14: "  * x", 17: "## tangdown:모름"}, []string{"t.md:17: unknown tangdown section"}},
		{"empty subject section", map[int]string{2: ""}, []string{"t.md:1: tangdown:주제 requires '이 문서는 `패키지` 의 `이름` 이다'"}},
		{"empty cases section", map[int]string{13: "", 14: "", 15: ""}, []string{"t.md:12: tangdown:사안 requires at least one"}},
		{"missing subject", map[int]string{1: "", 2: ""}, []string{"t.md:1: tangdown:주제 section is required"}},
		{"consecutive spaces name", map[int]string{14: "  1. `금  액` 은 필수다"}, []string{"t.md:14: invalid name \"금  액\": consecutive spaces in name"}},
		{"invalid utf8 name", map[int]string{14: "  1. `금\xff액` 은 필수다"}, []string{"t.md:14: invalid name", "invalid UTF-8"}},
		{"empty backtick name", map[int]string{14: "  1. `` 은 필수다"}, []string{"t.md:14: invalid name \"\": empty name"}},
		{"padded backtick name", map[int]string{14: "  1. ` 금액` 은 필수다"}, []string{"t.md:14: invalid name \" 금액\": leading or trailing whitespace in name"}},
		{"control backtick name", map[int]string{14: "  1. `금\x01액` 은 필수다"}, []string{"t.md:14: invalid name", "control character in name"}},
		{"unbalanced backtick", map[int]string{14: "  1. `금액 은 필수다"}, []string{"t.md:14: "}},
		{"gate over 100", map[int]string{19: "  1. `출금` 확신 150% 이상이면 `x` 한다"}, []string{"t.md:19: certainty percent 150 is out of range 0..100"}},
		{"ordered gap", map[int]string{14: "  1. `금액` 은 필수다", 15: "  3. `큰 금액` 은 일반 규칙이다"}, []string{"t.md:15: ordered list item numbered 3, expected 2"}},
		{"unordered case body", map[int]string{14: "  - `금액` 은 필수다"}, []string{"t.md:14: 사안 본문 항목 \"`금액` 은 필수다\" 은 번호 목록"}},
		{"unordered endpoint body", map[int]string{19: "  - `출금` 면 `f` 한다"}, []string{"t.md:19: 업무 본문 항목"}},
		{"unordered internal body", map[int]string{23: "  - `f` 한다"}, []string{"t.md:23: 내부 본문 항목"}},
		{"do in case", map[int]string{15: "  2. `큰 금액` 은 일반 규칙이다\n  3. `큰 금액` 면 `x` 한다"}, []string{"t.md:16: 사안 \"출금\": 사안은 판정만 한다"}},
		{"unless with gate", map[int]string{19: "  1. `출금` 이 아니면 확신 75% 이상이면 `f` 한다"}, []string{"t.md:19: "}},
		{"undo in endpoint", map[int]string{19: "  1. `출금` 면 `f` 로 되돌린다"}, []string{"t.md:19: 업무 \"이체\": 되돌린다는 본문에서 받지 않는다"}},
		{"run in endpoint", map[int]string{19: "  1. `출금` 진행한다"}, []string{"t.md:19: 업무 \"이체\": 진행한다·판정한다는 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다"}},
		{"check in internal", map[int]string{23: "  1. `출금` 판정한다"}, []string{"t.md:23: 내부 22행: 진행한다·판정한다는 본문에서 받지 않는다"}},
		{"undo in internal", map[int]string{23: "  1. `출금` 면 `f` 로 되돌린다"}, []string{"t.md:23: 내부 22행: 되돌린다는 본문에서 받지 않는다"}},
		{"unknown internal statement", map[int]string{23: "  1. 아무 말"}, []string{"t.md:23: 내부 22행: 알 수 없는 문장: \"아무 말\""}},
		{"unconditional endpoint do", map[int]string{19: "  1. 한 번만 `f` 한다\n  2. `출금` 이 아니면 `g` 한다"}, nil},
		{"errors collected", map[int]string{5: "- 한도 는 100 을 뜻한다", 14: "  1. `금액` 은 필수"}, []string{"t.md:5: ", "t.md:14: "}},
	}
	for _, c := range cases {
		lines := append([]string(nil), base...)
		for n, s := range c.set {
			lines[n] = s
		}
		src := strings.Join(lines[1:], "\n") + "\n"
		_, err := KoCodec{}.Encode([]byte(src), "t.md")
		if c.want == nil && err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
		}
		if c.want == nil {
			continue
		}
		if err == nil {
			t.Errorf("%s: expected error containing %q, got nil", c.name, c.want)
			continue
		}
		msg := err.Error()
		missing := slices.DeleteFunc(slices.Clone(c.want), func(w string) bool { return strings.Contains(msg, w) })
		if len(missing) > 0 {
			t.Errorf("%s: error %q missing %q", c.name, msg, missing)
		}
		if bad := slices.DeleteFunc(strings.Split(msg, "\n"), lineRe.MatchString); len(bad) > 0 {
			t.Errorf("%s: diagnostic lines without file:N position: %q", c.name, bad)
		}
	}
}
