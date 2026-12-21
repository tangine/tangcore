//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEncodeLiteralKo — B7: stray words in definition literals, attached particles, 다음 을, every-until without comma, unknown interval units
package ko

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// TestEncodeLiteralKo encodes one small document per case: a case either fails
// with every wanted "t.md:N: …" fragment, or succeeds and its AST JSON holds
// every wanted fragment.
func TestEncodeLiteralKo(t *testing.T) {
	head := "## tangdown:주제\n- 이 문서는 `p` 의 `t` 이다\n\n"
	tail := "\n## tangdown:사안\n- `c` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	def := func(stmt string) string {
		return head + "## tangdown:정의\n- " + stmt + "\n\n## tangdown:규칙\n- `r` 은 `f` 쓰는 규칙이다\n" + tail
	}
	every := func(trig string) string {
		return head + "## tangdown:규칙\n- `r` 은 `f` 쓰는 규칙이다\n" + tail + "\n## tangdown:내부\n- " + trig + "\n  1. `c` 면 `f` 한다\n"
	}
	cases := []struct {
		name    string
		src     string
		wantErr string
		wantAST []string
	}{
		{"p27 만 in definition", def("`신용 기준` 은 650 만 뜻한다"), "t.md:5: unquoted literal \"650 만\"", nil},
		{"m01 particle omitted", def("`마을 이름` 은 마을 뜻한다"), "", []string{`"value": "마을"`}},
		{"m02 particle attached", def("`마을 이름` 은 마을을 뜻한다"), "", []string{`"value": "마을"`}},
		{"m03 other allomorph", def("`마을 이름` 은 마을 를 뜻한다"), "", []string{`"value": "마을"`}},
		{"number attached", def("`한도` 는 650을 뜻한다"), "", []string{`"value": "650"`}},
		{"quoted 다음 is a constant", def("`구분` 은 \"다음\" 을 뜻한다"), "", []string{`"value": "다음"`}},
		{"empty value", def("`한도` 는 을 뜻한다"), "t.md:5: expected a value", nil},
		{"k24 다음 을 spaced", def("`신청인` 은 다음 을 뜻한다\n  - `연소득` 을 가진다, 타입 Currency"), "", []string{`"name": "연소득"`}},
		{"d0 bare 다음 without fields", def("`빈칸` 은 다음 을 뜻한다"), "t.md:5: expected a value or nested", nil},
		{"p17 until without comma", every("매 30초마다 `c` 까지"), "", []string{`"interval": "30s"`, `"until": "c"`}},
		{"until with comma", every("매 30초마다, `c` 까지"), "", []string{`"interval": "30s"`, `"until": "c"`}},
		{"clock time", every("매 7:00"), "", []string{`"interval": "7:00"`}},
		{"canonical ascii", every("매 1h30m마다"), "", []string{`"interval": "1h30m"`}},
		{"unknown unit", every("매 30바나나마다"), "t.md:12: unrecognized interval \"30바나나\"", nil},
		{"spaced unknown unit", every("매 30 바나나마다"), "t.md:12: unrecognized interval", nil},
		{"unit without number", every("매 초마다"), "t.md:12: unrecognized interval", nil},
	}
	for _, c := range cases {
		d, err := KoCodec{}.Encode([]byte(c.src), "t.md")
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%s: error = %v, want containing %q", c.name, err, c.wantErr)
		}
		if c.wantErr == "" && err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
		}
		if c.wantErr != "" || err != nil {
			continue
		}
		js, _ := json.MarshalIndent(d.AST, "", " ")
		missing := slices.DeleteFunc(slices.Clone(c.wantAST), func(w string) bool { return strings.Contains(string(js), w) })
		if len(missing) > 0 {
			t.Errorf("%s: AST missing %q\n%s", c.name, missing, js)
		}
	}
}
