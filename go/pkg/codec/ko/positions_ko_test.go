//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestPositionsKo — Encode fills every statement position and sub-element span of a KO document with the byte columns of its source
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestPositionsKo encodes a Korean document (multi-byte Hangul, nested and
// ordered items, a struct field, a file definition, rule arguments with a
// nested object and array, a checking reference, defeat and supersede edges
// including a chain, a do statement with an alias-qualified condition,
// nested arguments and an output block, and an internal trigger) and checks
// each position against the span of its text in the source: statements cover
// their text after the list marker, names their backticks, references the
// whole `alias`.`name` chain, argument keys and values their text as written.
func TestPositionsKo(t *testing.T) {
	src := strings.Join([]string{
		"# 위치",
		"",
		"## tangdown:주제",
		"- 이 문서는 `가게` 의 `주문서` 이다",
		"",
		"## tangdown:참조",
		"- `은행` 은 `../은행` 에서 참조한다",
		"- `계산` 은 `app/calc` 에서 참조한다",
		"",
		"## tangdown:정의",
		"- `한도` 는 650 을 뜻한다, 타입 `계산`.`금액`",
		"- `손님` 은 다음을 뜻한다",
		"  - `이름` 을 가진다, 타입 Text",
		"- `파일 목록` 은 `JSON list` 을 \"./blocked.json\" 파일에서 읽는다",
		"",
		"## tangdown:규칙",
		"- `신용 충분` 은 `한도` 그리고 {값: 맥락[\"점수\"], 옵션: {깊이: [1, \"가\"]}} 을 기준으로 하는 `계산`.`creditOK` 쓰는 규칙이다",
		"",
		"## tangdown:사안",
		"- `주문 가능` 의 경우에",
		"  1. `손님` 은 필수다",
		"  2. `신용 충분` 은 일반 규칙이다",
		"  3. `잔고 확인` 은 `은행`.`잔고 있음` 판정 쓰는 반박 규칙이다",
		"  4. `가` 는 일반 규칙이다",
		"  5. `잔고 확인` 이면 `신용 충분` 무효다",
		"  6. `가` 면 `신용 충분` 을 0.5의 세기로 공격한다",
		"  7. `가` 면 `잔고 확인` 배제한다",
		"  8. `신용 충분` > `잔고 확인` > `가` 순서로 배제한다",
		"",
		"## tangdown:업무",
		"- `주문` 을 한다면",
		"  1. `손님` 은 필수다",
		"  2. `은행`.`잔고 있음` 이면 한 번만 {목록: [맥락[\"가\"][\"나\"], {키: \"값\"}], 수: 3} 로 `계산`.`합계` 해서 {총액: 맥락[\"합\"][\"총\"]} 에 쓴다",
		"  3. `계산`.`시작` 한다",
		"",
		"## tangdown:내부",
		"- 매 1분마다",
		"  1. `주문 가능` 이면 `계산`.`틱` 한다",
		"",
	}, "\n")
	lines := strings.Split(src, "\n")
	d, err := KoCodec{}.Encode([]byte(src), "pos.md")
	if err != nil {
		t.Fatal(err)
	}
	a := d.AST
	stmt := func(line int) ast.Span {
		text := strings.TrimSpace(lines[line-1])
		_, body, _ := strings.Cut(text, " ")
		return wantSpanKo(t, lines, line, "", body)
	}
	c, ep, rule := a.Cases[0], a.Provides[0], a.Rules[0]
	do := ep.Execs[0]
	chain := c.Supersedes[1:]
	for _, tt := range []struct {
		name      string
		got, want ast.Span
	}{
		{"subject", a.SubjectSpan, stmt(4)},
		{"package", a.PackageSpan, wantSpanKo(t, lines, 4, "", "`가게`")},
		{"subject name", a.SubjectNameSpan, wantSpanKo(t, lines, 4, "", "`주문서`")},
		{"see", stmtSpanKo(a.Sees[0].Line, a.Sees[0].Col, a.Sees[0].EndLine, a.Sees[0].EndCol), stmt(7)},
		{"see alias", a.Sees[0].AliasSpan, wantSpanKo(t, lines, 7, "", "`은행`")},
		{"see package", a.Sees[0].PackageSpan, wantSpanKo(t, lines, 7, "", "`../은행`")},
		{"def", stmtSpanKo(a.Defs[0].Line, a.Defs[0].Col, a.Defs[0].EndLine, a.Defs[0].EndCol), stmt(11)},
		{"def name", a.Defs[0].NameSpan, wantSpanKo(t, lines, 11, "", "`한도`")},
		{"def spec", a.Defs[0].SpecRef.Span, wantSpanKo(t, lines, 11, "", "`계산`.`금액`")},
		{"struct name", a.Defs[1].NameSpan, wantSpanKo(t, lines, 12, "", "`손님`")},
		{"field", stmtSpanKo(a.Defs[1].Fields[0].Line, a.Defs[1].Fields[0].Col, a.Defs[1].Fields[0].EndLine, a.Defs[1].Fields[0].EndCol), stmt(13)},
		{"field name", a.Defs[1].Fields[0].NameSpan, wantSpanKo(t, lines, 13, "", "`이름`")},
		{"file def", stmtSpanKo(a.Defs[2].Line, a.Defs[2].Col, a.Defs[2].EndLine, a.Defs[2].EndCol), stmt(14)},
		{"file def name", a.Defs[2].NameSpan, wantSpanKo(t, lines, 14, "", "`파일 목록`")},
		{"rule", stmtSpanKo(rule.Line, rule.Col, rule.EndLine, rule.EndCol), stmt(17)},
		{"rule name", rule.NameSpan, wantSpanKo(t, lines, 17, "", "`신용 충분`")},
		{"rule using", rule.Using.Span, wantSpanKo(t, lines, 17, "", "`계산`.`creditOK`")},
		{"rule arg name", rule.Args[0].NameSpan, wantSpanKo(t, lines, 17, "{", "값")},
		{"rule arg value", rule.Args[0].ValueSpan, wantSpanKo(t, lines, 17, "", "맥락[\"점수\"]")},
		{"rule object name", rule.Args[1].NameSpan, wantSpanKo(t, lines, 17, "", "옵션")},
		{"rule object value", rule.Args[1].ValueSpan, wantSpanKo(t, lines, 17, "옵션: ", "{깊이: [1, \"가\"]}")},
		{"nested name", rule.Args[1].Items[0].NameSpan, wantSpanKo(t, lines, 17, "", "깊이")},
		{"nested array", rule.Args[1].Items[0].ValueSpan, wantSpanKo(t, lines, 17, "", "[1, \"가\"]")},
		{"array element", rule.Args[1].Items[0].Items[1].ValueSpan, wantSpanKo(t, lines, 17, "[1, ", "\"가\"")},
		{"case", stmtSpanKo(c.Line, c.Col, c.EndLine, c.EndCol), stmt(20)},
		{"case name", c.NameSpan, wantSpanKo(t, lines, 20, "", "`주문 가능`")},
		{"require", stmtSpanKo(c.Requires[0].Line, c.Requires[0].Col, c.Requires[0].EndLine, c.Requires[0].EndCol), stmt(21)},
		{"require field", c.Requires[0].FieldSpan, wantSpanKo(t, lines, 21, "", "`손님`")},
		{"node", stmtSpanKo(c.Nodes[1].Line, c.Nodes[1].Col, c.Nodes[1].EndLine, c.Nodes[1].EndCol), stmt(23)},
		{"node name", c.Nodes[1].NameSpan, wantSpanKo(t, lines, 23, "", "`잔고 확인`")},
		{"checking", c.Nodes[1].Checking.Span, wantSpanKo(t, lines, 23, "", "`은행`.`잔고 있음`")},
		{"attack", stmtSpanKo(c.Attacks[0].Line, c.Attacks[0].Col, c.Attacks[0].EndLine, c.Attacks[0].EndCol), stmt(25)},
		{"attacker", c.Attacks[0].AttackerSpan, wantSpanKo(t, lines, 25, "", "`잔고 확인`")},
		{"target", c.Attacks[0].TargetSpan, wantSpanKo(t, lines, 25, "", "`신용 충분`")},
		{"force target", c.Attacks[1].TargetSpan, wantSpanKo(t, lines, 26, "", "`신용 충분`")},
		{"supersede", stmtSpanKo(c.Supersedes[0].Line, c.Supersedes[0].Col, c.Supersedes[0].EndLine, c.Supersedes[0].EndCol), stmt(27)},
		{"superseded", c.Supersedes[0].SupersededSpan, wantSpanKo(t, lines, 27, "", "`잔고 확인`")},
		{"chain stmt", stmtSpanKo(chain[2].Line, chain[2].Col, chain[2].EndLine, chain[2].EndCol), stmt(28)},
		{"chain 1>2", chain[0].SupersededSpan, wantSpanKo(t, lines, 28, "", "`잔고 확인`")},
		{"chain 1>3", chain[1].SupersededSpan, wantSpanKo(t, lines, 28, "", "`가`")},
		{"chain 2>3 superseder", chain[2].SupersederSpan, wantSpanKo(t, lines, 28, "", "`잔고 확인`")},
		{"endpoint", stmtSpanKo(ep.Line, ep.Col, ep.EndLine, ep.EndCol), stmt(31)},
		{"endpoint name", ep.NameSpan, wantSpanKo(t, lines, 31, "", "`주문`")},
		{"endpoint require", ep.Requires[0].FieldSpan, wantSpanKo(t, lines, 32, "", "`손님`")},
		{"do", stmtSpanKo(do.Line, do.Col, do.EndLine, do.EndCol), stmt(33)},
		{"do condition", do.CondSpan, wantSpanKo(t, lines, 33, "", "`은행`.`잔고 있음`")},
		{"do func", do.Func.Span, wantSpanKo(t, lines, 33, "", "`계산`.`합계`")},
		{"do arg name", do.Args[0].NameSpan, wantSpanKo(t, lines, 33, "", "목록")},
		{"do arg array", do.Args[0].ValueSpan, wantSpanKo(t, lines, 33, "", "[맥락[\"가\"][\"나\"], {키: \"값\"}]")},
		{"do array ctx", do.Args[0].Items[0].ValueSpan, wantSpanKo(t, lines, 33, "", "맥락[\"가\"][\"나\"]")},
		{"do array object key", do.Args[0].Items[1].Items[0].NameSpan, wantSpanKo(t, lines, 33, "", "키")},
		{"do array object value", do.Args[0].Items[1].Items[0].ValueSpan, wantSpanKo(t, lines, 33, "", "\"값\"")},
		{"do number", do.Args[1].ValueSpan, wantSpanKo(t, lines, 33, "수: ", "3")},
		{"output name", do.Outputs[0].NameSpan, wantSpanKo(t, lines, 33, "", "총액")},
		{"output key", do.Outputs[0].KeySpan, wantSpanKo(t, lines, 33, "", "맥락[\"합\"][\"총\"]")},
		{"unconditional", ep.Execs[1].CondSpan, ast.Span{}},
		{"internal", stmtSpanKo(a.Internals[0].Line, a.Internals[0].Col, a.Internals[0].EndLine, a.Internals[0].EndCol), stmt(37)},
		{"internal do", stmtSpanKo(a.Internals[0].Execs[0].Line, a.Internals[0].Execs[0].Col, a.Internals[0].Execs[0].EndLine, a.Internals[0].Execs[0].EndCol), stmt(38)},
	} {
		if tt.got != tt.want {
			t.Errorf("%s: span %+v, want %+v", tt.name, tt.got, tt.want)
		}
	}
}
