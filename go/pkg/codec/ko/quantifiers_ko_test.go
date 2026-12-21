//ff:func feature=tangdown type=parser control=sequence
//ff:what TestQuantifiersKo — read both quantifiers and nested endpoint loops
package ko

import "testing"

func TestQuantifiersKo(t *testing.T) {
	src := "## tangdown:주제\n- 이 문서는 `p` 의 `x` 이다\n\n## tangdown:사안\n- `배포가능` 의 경우에\n" +
		"  1. `통과` 는 맥락[\"목록\"] 의 모든 `파일` 이 `정상` 판정 쓰는 일반 규칙이다\n" +
		"  2. `금지` 는 맥락[\"목록\"] 의 `파일` 중 하나라도 `위험` 판정 쓰는 예외 규칙이다\n" +
		"  3. `금지` 면 `통과` 무효다\n\n## tangdown:업무\n- `검증` 을 한다면\n" +
		"  1. 맥락[\"목록\"] 의 각 `파일` 에 대하여\n    1. `측정` 한다\n    2. 맥락[\"행\"] 의 모든 `줄` 에 대하여\n      1. `정상` 면 `기록` 한다\n"
	d, err := KoCodec{}.Encode([]byte(src), "p.md")
	if err != nil {
		t.Fatal(err)
	}
	n := d.AST.Cases[0].Nodes
	if n[0].Quantifier.Mode != "all" || n[1].Quantifier.Mode != "any" || len(d.AST.Provides[0].Execs[1].Each) != 2 {
		t.Fatal(d.AST)
	}
}
