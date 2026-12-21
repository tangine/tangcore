//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestPackageLocaleCodes — the KO and EN forms of each faulty package draw the same package-check codes
package registry

import (
	"reflect"
	"strings"
	"testing"
)

// TestPackageLocaleCodes writes each package fault once in Korean and once in
// English — package name mismatch (TGV-029), a case declared twice across
// documents (TGV-030), a document name declared twice (TGV-031), a do
// condition or checking node naming a case another TANGDOWN package lacks
// (TGV-009), a case judged through a Go-package alias (TGV-028), document
// files whose Go file names are reserved (TGV-038) — and checks
// that both locales draw the same non-empty codes from DiagnosePackage; a
// clean pair (a same-package case used by name, a do conditioned on another
// package's case) draws none in either.
func TestPackageLocaleCodes(t *testing.T) {
	koDoc := func(pkg, name, body string) string {
		return "## tangdown:주제\n- 이 문서는 `" + pkg + "` 의 `" + name + "` 이다\n\n" + body
	}
	enDoc := func(pkg, name, body string) string {
		return "## tangdown:Subject\n- this document is `" + name + "` of `" + pkg + "`\n\n" + body
	}
	const koSee = "## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n- `adm` 은 `../adm` 에서 참조한다\n\n## tangdown:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n\n"
	const enSee = "## tangdown:See\n- see `f` from `app/f`\n- see `adm` from `../adm`\n\n## tangdown:Rules\n- `r` uses `f`.`R`\n\n"
	koCase := func(c string) string {
		return "## tangdown:사안\n- `" + c + "` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	}
	enCase := func(c string) string { return "## tangdown:Cases\n- in case of `" + c + "`\n  1. `r` is a general rule\n" }
	koDo := func(cond string) string {
		return "## tangdown:업무\n- `e` 를 한다면\n  1. " + cond + " 면 `f`.`G` 한다\n"
	}
	enDo := func(cond string) string {
		return "## tangdown:Provides\n- provides `e`\n  1. do `f`.`G` when " + cond + "\n"
	}
	adm := map[string]string{"adm/a.md": "## tangdown:Subject\n- this document is `a` of `adm`\n\n## tangdown:See\n- see `f` from `app/f`\n\n## tangdown:Rules\n- `r` uses `f`.`R`\n\n" + enCase("ok")}
	with := func(m map[string]string) map[string]string {
		for k, v := range adm {
			m[k] = v
		}
		return m
	}
	pairs := []struct {
		name   string
		ko, en map[string]string
		clean  bool
	}{
		{"package name mismatch", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koCase("x")), "pkg/b.md": koDoc("other", "b", koSee+koCase("y"))}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enCase("x")), "pkg/b.md": enDoc("other", "b", enSee+enCase("y"))}), false},
		{"case declared twice", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koCase("x")), "pkg/b.md": koDoc("pkg", "b", koSee+koCase("x"))}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enCase("x")), "pkg/b.md": enDoc("pkg", "b", enSee+enCase("x"))}), false},
		{"document name twice", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koCase("x")), "pkg/b.md": koDoc("pkg", "a", koSee+koCase("y"))}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enCase("x")), "pkg/b.md": enDoc("pkg", "a", enSee+enCase("y"))}), false},
		{"do condition case missing in package", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koDo("`adm`.`없음`"))}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enDo("`adm`.`없음`"))}), false},
		{"do condition through a Go alias", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koDo("`f`.`ok`"))}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enDo("`f`.`ok`"))}), false},
		{"checking a missing case", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+"## tangdown:사안\n- `x` 의 경우에\n  1. `k` 는 `adm`.`없음` 판정 쓰는 일반 규칙이다\n")}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+"## tangdown:Cases\n- in case of `x`\n  1. `k` is a general rule checking `adm`.`없음`\n")}), false},
		{"reserved file name", with(map[string]string{"pkg/tangdown_helpers.md": koDoc("pkg", "a", koSee+koCase("x")), "pkg/b_linux.md": koDoc("pkg", "b", "## tangdown:업무\n- `e` 를 한다면\n  1. `f`.`G` 한다\n")}), with(map[string]string{"pkg/tangdown_helpers.md": enDoc("pkg", "a", enSee+enCase("x")), "pkg/b_linux.md": enDoc("pkg", "b", "## tangdown:Provides\n- provides `e`\n  1. do `f`.`G`\n")}), false},
		{"clean", with(map[string]string{"pkg/a.md": koDoc("pkg", "a", koSee+koCase("x")), "pkg/b.md": koDoc("pkg", "b", "## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n- `adm` 은 `../adm` 에서 참조한다\n\n"+koDo("`x`")+"  2. `adm`.`ok` 이 아니면 `f`.`H` 한다\n")}), with(map[string]string{"pkg/a.md": enDoc("pkg", "a", enSee+enCase("x")), "pkg/b.md": enDoc("pkg", "b", "## tangdown:See\n- see `f` from `app/f`\n- see `adm` from `../adm`\n\n"+enDo("`x`")+"  2. do `f`.`H` unless `adm`.`ok`\n")}), true},
	}
	var diffs []string
	for _, p := range pairs {
		k, e := packageCodes(t, p.ko), packageCodes(t, p.en)
		if (len(k) == 0) != p.clean || !reflect.DeepEqual(k, e) {
			diffs = append(diffs, p.name+": ko "+strings.Join(k, ",")+" / en "+strings.Join(e, ","))
		}
	}
	if len(diffs) > 0 {
		t.Fatalf("package code mismatches:\n%s", strings.Join(diffs, "\n"))
	}
}
