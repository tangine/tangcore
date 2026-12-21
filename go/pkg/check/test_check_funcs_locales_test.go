//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestCheckFuncsLocales — each Funcs check fault, written in KO and in EN, gives the same TGV code from tangdown check md
package check

import (
	"path/filepath"
	"testing"
)

// TestCheckFuncsLocales lays out a throwaway module with a package calls
// (Funcs: the do Respond, in: code, out: id; the rule Allow, in: user-id)
// and a package nofuncs without Funcs, then checks one document per fault
// and locale with checkFile: a package without Funcs (TGV-033), an unlisted
// function (TGV-034), a rule function in a do (TGV-035), an argument and an
// output name outside the Usage (TGV-036, TGV-037), a call through a See
// whose package the module does not have (TGV-040). Each document draws
// exactly its code, in both locales.
func TestCheckFuncsLocales(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":             "module example.com/fx\n\ngo 1.22\n",
		"tangine/tangine.go": "package tangine\n\ntype Context interface{}\n\ntype Backing map[string]any\n\ntype FuncEntry struct {\n\tFn    any\n\tUsage string\n}\n\ntype Registry map[string]FuncEntry\n",
		"calls/calls.go": "package calls\n\nimport \"example.com/fx/tangine\"\n\nvar Funcs = tangine.Registry{\n\t\"Respond\": {Fn: Respond, Usage: \"in:\\n  code: int64\\nout:\\n  id: string\\n\"},\n\t\"Allow\":   {Fn: Allow, Usage: \"in:\\n  user-id: int64\\n\"},\n}\n\n" +
			"func Respond(ctx tangine.Context, backing tangine.Backing) error { return nil }\n\nfunc Allow(tangine.Context, tangine.Backing) (float64, any) { return 1, nil }\n",
		"nofuncs/nofuncs.go": "package nofuncs\n",
	}
	for name, src := range files {
		writeCheckFile(t, filepath.Join(dir, name), src)
	}
	const koHead = "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `c` 는 `calls` 에서 참조한다\n- `nf` 는 `nofuncs` 에서 참조한다\n- `m` 는 `missing` 에서 참조한다\n\n"
	const enHead = "## tangdown:Subject\n- this document is `d` of `p`\n\n## tangdown:See\n- see `c` from `calls`\n- see `nf` from `nofuncs`\n- see `m` from `missing`\n\n"
	koRule := func(fn string) string {
		return koHead + "## tangdown:규칙\n- `r` 은 " + fn + " 쓰는 규칙이다\n\n## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	}
	enRule := func(fn string) string {
		return enHead + "## tangdown:Rules\n- `r` uses " + fn + "\n\n## tangdown:Cases\n- in case of `C`\n  1. `r` is a general rule\n"
	}
	koDo := func(stmt string) string { return koHead + "## tangdown:업무\n- `e` 를 한다면\n  1. " + stmt + "\n" }
	enDo := func(stmt string) string { return enHead + "## tangdown:Provides\n- provides `e`\n  1. " + stmt + "\n" }
	cases := []struct{ code, ko, en string }{
		{"TGV-033", koRule("`nf`.`X`"), enRule("`nf`.`X`")},
		{"TGV-034", koRule("`c`.`Nope`"), enRule("`c`.`Nope`")},
		{"TGV-035", koDo("`c`.`Allow` 한다"), enDo("do `c`.`Allow`")},
		{"TGV-036", koDo("{zzz: 1} 로 `c`.`Respond` 한다"), enDo("do `c`.`Respond` with {zzz: 1}")},
		{"TGV-040", koRule("`m`.`X`"), enRule("`m`.`X`")},
		{"TGV-037", koDo("`c`.`Respond` 해서 {zzz: 맥락[\"k\"]} 에 쓴다"), enDo("do `c`.`Respond` into {zzz: ctx[\"k\"]}")},
	}
	type doc struct{ code, loc, src string }
	var docs []doc
	for _, tc := range cases {
		docs = append(docs, doc{tc.code, "ko", tc.ko}, doc{tc.code, "en", tc.en})
	}
	for _, d := range docs {
		p := filepath.Join(dir, d.code+"-"+d.loc+".md")
		writeCheckFile(t, p, d.src)
		diags, err := checkFile(p)
		if err != nil || len(diags) != 1 || diags[0].Code != d.code {
			t.Errorf("%s %s: %v, %v", d.code, d.loc, diags, err)
		}
	}
}
