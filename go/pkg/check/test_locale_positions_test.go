//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestLocalePositions — the same fault written in KO and in EN is reported at the line and byte columns of the offending part in each source
package check

import (
	"fmt"
	"path/filepath"
	"testing"
)

// TestLocalePositions checks, per fault, a Korean and an English document
// with checkFile (validate, then the Funcs check against a throwaway module
// like TestCheckFuncsLocales'): the diagnostic's code, line and byte columns
// — Pos at the start of the offending part, End just past it — must be those
// of the part as written in that source (the nth occurrence of tok in the
// line; Hangul makes byte and rune columns differ). The parts cover the
// names, references, argument keys and values, outputs, See alias and the
// subject statement each parser locates.
func TestLocalePositions(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":             "module example.com/fx\n\ngo 1.22\n",
		"tangine/tangine.go": "package tangine\n\ntype Context interface{}\n\ntype Backing map[string]any\n\ntype FuncEntry struct {\n\tFn    any\n\tUsage string\n}\n\ntype Registry map[string]FuncEntry\n",
		"calls/calls.go": "package calls\n\nimport \"example.com/fx/tangine\"\n\nvar Funcs = tangine.Registry{\n\t\"Respond\": {Fn: Respond, Usage: \"in:\\n  code: int64\\nout:\\n  id: string\\n\"},\n}\n\n" +
			"func Respond(ctx tangine.Context, backing tangine.Backing) error { return nil }\n",
	} {
		writeCheckFile(t, filepath.Join(dir, name), src)
	}
	const koHead = "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `c` 는 `calls` 에서 참조한다\n\n"
	const enHead = "## tangdown:Subject\n- this document is `d` of `p`\n\n## tangdown:See\n- see `c` from `calls`\n\n"
	koCase := "## tangdown:사안\n- `가능` 의 경우에\n  1. `조건` 은 일반 규칙이다\n\n"
	enCase := "## tangdown:Cases\n- in case of `가능`\n  1. `조건` is a general rule\n\n"
	koDo := func(stmt string) string {
		return koHead + koCase + "## tangdown:업무\n- `처리` 를 한다면\n  1. " + stmt + "\n"
	}
	enDo := func(stmt string) string {
		return enHead + enCase + "## tangdown:Provides\n- provides `처리`\n  1. " + stmt + "\n"
	}
	type side struct {
		src, tok  string
		line, nth int
	}
	cases := []struct {
		name, code, file string
		ko, en           side
	}{
		{"missing do condition case", "TGV-009", "d.md",
			side{koDo("`없는 사안` 이면 `c`.`Respond` 한다"), "`없는 사안`", 13, 0},
			side{enDo("do `c`.`Respond` when `없는 사안`"), "`없는 사안`", 13, 0}},
		{"duplicate case name", "TGV-002", "d.md",
			side{koHead + koCase + "- `가능` 의 경우에\n  1. `조건` 은 일반 규칙이다\n", "`가능`", 11, 0},
			side{enHead + enCase + "- in case of `가능`\n  1. `조건` is a general rule\n", "`가능`", 11, 0}},
		{"undeclared alias in a rule", "TGV-010", "d.md",
			side{koHead + "## tangdown:규칙\n- `규칙` 은 `없음`.`F` 쓰는 규칙이다\n\n" + koCase, "`없음`.`F`", 8, 0},
			side{enHead + "## tangdown:Rules\n- `규칙` uses `없음`.`F`\n\n" + enCase, "`없음`.`F`", 8, 0}},
		{"argument name written twice", "TGV-020", "d.md",
			side{koDo("`가능` 이면 {code: 1, code: 2} 로 `c`.`Respond` 한다"), "code", 13, 1},
			side{enDo("do `c`.`Respond` with {code: 1, code: 2} when `가능`"), "code", 13, 1}},
		{"output written twice", "TGV-021", "d.md",
			side{koDo("`가능` 이면 `c`.`Respond` 해서 {id: 맥락[\"같은\"], id2: 맥락[\"같은\"]} 에 쓴다"), "맥락[\"같은\"]", 13, 1},
			side{enDo("do `c`.`Respond` into {id: ctx[\"같은\"], id2: ctx[\"같은\"]} when `가능`"), "ctx[\"같은\"]", 13, 1}},
		{"See alias that is not a Go identifier", "TGV-011", "d.md",
			side{"## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `별-칭` 는 `x` 에서 참조한다\n\n" + koCase, "`별-칭`", 5, 0},
			side{"## tangdown:Subject\n- this document is `d` of `p`\n\n## tangdown:See\n- see `별-칭` from `x`\n\n" + enCase, "`별-칭`", 5, 0}},
		{"package name main", "TGV-023", "d.md",
			side{"## tangdown:주제\n- 이 문서는 `main` 의 `문서` 이다\n\n" + koCase, "`main`", 2, 0},
			side{"## tangdown:Subject\n- this document is `문서` of `main`\n\n" + enCase, "`main`", 2, 0}},
		{"reserved Go file name", "TGV-038", "d_test.md",
			side{"## tangdown:주제\n- 이 문서는 `p` 의 `문서` 이다\n\n" + koCase, "이 문서는 `p` 의 `문서` 이다", 2, 0},
			side{"## tangdown:Subject\n- this document is `문서` of `p`\n\n" + enCase, "this document is `문서` of `p`", 2, 0}},
		{"function not in Funcs", "TGV-034", "d.md",
			side{koDo("`가능` 이면 `c`.`Nope` 한다"), "`c`.`Nope`", 13, 0},
			side{enDo("do `c`.`Nope` when `가능`"), "`c`.`Nope`", 13, 0}},
		{"argument name not in Usage", "TGV-036", "d.md",
			side{koDo("`가능` 이면 {코드: 1} 로 `c`.`Respond` 한다"), "코드", 13, 0},
			side{enDo("do `c`.`Respond` with {코드: 1} when `가능`"), "코드", 13, 0}},
		{"output name not in Usage", "TGV-037", "d.md",
			side{koDo("`가능` 이면 `c`.`Respond` 해서 {아이디: 맥락[\"k\"]} 에 쓴다"), "아이디", 13, 0},
			side{enDo("do `c`.`Respond` into {아이디: ctx[\"k\"]} when `가능`"), "아이디", 13, 0}},
	}
	type run struct {
		name, code, file, loc string
		s                     side
	}
	var runs []run
	for _, tc := range cases {
		runs = append(runs, run{tc.name, tc.code, tc.file, "ko", tc.ko}, run{tc.name, tc.code, tc.file, "en", tc.en})
	}
	for i, r := range runs {
		p := filepath.Join(dir, fmt.Sprint(i), r.file)
		writeCheckFile(t, p, r.s.src)
		diags, err := checkFile(p)
		if err != nil || len(diags) != 1 || diags[0].Code != r.code {
			t.Errorf("%s (%s): %v, %v; want one %s", r.name, r.loc, diags, err, r.code)
			continue
		}
		col, end := tokenCols(t, r.s.src, r.s.line, r.s.tok, r.s.nth)
		if d := diags[0]; d.Pos.Line != r.s.line || d.Pos.Col != col || d.End.Line != r.s.line || d.End.Col != end {
			t.Errorf("%s (%s): at %d:%d-%d:%d, want %d:%d-%d:%d (%q)", r.name, r.loc, d.Pos.Line, d.Pos.Col, d.End.Line, d.End.Col, r.s.line, col, r.s.line, end, r.s.tok)
		}
	}
}
