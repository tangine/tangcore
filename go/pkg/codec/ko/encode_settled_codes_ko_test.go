//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEncodeSettledCodesKo — whole KO documents draw the codes DIAGNOSTICS.ko.md settles, as their EN counterparts do
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestEncodeSettledCodesKo(t *testing.T) {
	const head = "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n\n"
	const rules = "## tangdown:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n\n"
	const cases = "## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	def := func(s string) string { return head + "## tangdown:정의\n- " + s + "\n\n" + rules + cases }
	docs := []struct{ src, want string }{
		{def("`x` 는 [\"a\"] 을 뜻한다\n  - `y` 를 가진다, 타입 Text"), diag.CodeNoNestedItems},
		{def("`x` 는 `JSON list` 을 ./x.json 파일에서 읽는다"), diag.CodeDefinitionValue},
		{head + rules + cases + "\n## tangdown:업무\n- `e` 를 한다면\n  1. `C` 확신 7.5% 이상이면 `f`.`G` 한다\n", diag.CodeNumber},
		{head + rules + cases + "\n## tangdown:업무\n- `e` 를 한다면 덤\n  1. `f`.`G` 한다\n", diag.CodeTrailingText},
		{head + rules + cases + "\n## tangdown:업무\n- 아무 말\n  1. `f`.`G` 한다\n", diag.CodeUnknownStatement},
	}
	for _, d := range docs {
		_, err := KoCodec{}.Encode([]byte(d.src), "t.md")
		if l, _ := diag.FromError(err); len(l) != 1 || l[0].Code != d.want {
			t.Errorf("%q: got %v, want one %s", d.src[len(head):], err, d.want)
		}
	}
}
