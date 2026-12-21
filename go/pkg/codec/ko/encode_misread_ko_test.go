//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEncodeMisreadKo — the audited misreads S1–S4 are TGP-014 errors at their line, canonical forms still parse
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestEncodeMisreadKo(t *testing.T) {
	doc := func(see, rule, caseLine, do string) string {
		return "## tangdown:주제\n- 이 문서는 `p` 의 `t` 이다\n\n## tangdown:참조\n- " + see +
			"\n\n## tangdown:규칙\n- " + rule +
			"\n\n## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n  2. " + caseLine +
			"\n\n## tangdown:업무\n- `E` 를 한다면\n  1. " + do + "\n"
	}
	good := []string{"`p` 는 `app/p` 에서 참조한다", "`n` 은 `f` 쓰는 규칙이다", "`y` 면 `r` 무효다", "`C` 면 `F` 한다"}
	if _, err := (KoCodec{}).Encode([]byte(doc(good[0], good[1], good[2], good[3])), "t.md"); err != nil {
		t.Fatalf("canonical document: %v", err)
	}
	misreads := []struct {
		slot int
		text string
		line int
	}{
		{3, "`C` 와 `F` 한다", 17}, {3, "`C` 를 `F` 한다", 17}, {3, "`C` 도 `F` 한다", 17},
		{3, "`C` 에서 `F` 한다", 17}, {3, "`C` 의 `F` 한다", 17}, {3, "`C` 를 {a: 1} 로 `F` 한다", 17},
		{1, "`n` 을 `f` 쓰는 규칙이다", 8}, {1, "`n` 은 `f` 를 쓰는 규칙이다", 8}, {1, "`n` 은 `x` 와 `f` 쓰는 규칙이다", 8},
		{2, "`y` 와 `r` 무효다", 13}, {2, "`y` 와 `r` 를 0.5의 세기로 공격한다", 13}, {2, "`r` 와 `y` 배제한다", 13},
		{0, "`app/p` 에서 `p` 를 참조한다", 5},
	}
	for _, m := range misreads {
		parts := append([]string(nil), good...)
		parts[m.slot] = m.text
		_, err := (KoCodec{}).Encode([]byte(doc(parts[0], parts[1], parts[2], parts[3])), "t.md")
		l, _ := diag.FromError(err)
		if len(l) != 1 || l[0].Code != diag.CodeSyntax || l[0].Pos.Line != m.line || !strings.HasPrefix(l[0].Message, "expected") && !strings.HasPrefix(l[0].Message, "unrecognized") {
			t.Errorf("%q: got %v, want one %s at line %d", m.text, err, diag.CodeSyntax, m.line)
		}
	}
}
