//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDiagnosePackageWith — reads before a later write, through do arguments and first-judged condition cases of this and a referenced package; unwritten keys only with host keys
package registry

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDiagnosePackageWith(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "adm", "a.md"), "## tangdown:주제\n- 이 문서는 `adm` 의 `a` 이다\n\n## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n\n"+
		"## tangdown:규칙\n- `s` 은 {v: 맥락[\"x\"]} 을 기준으로 하는 `f`.`R` 쓰는 규칙이다\n\n"+
		"## tangdown:사안\n- `D` 의 경우에\n  1. `s` 은 일반 규칙이다\n")
	p := filepath.Join(root, "p")
	writeTestFile(t, filepath.Join(p, "a.md"), "## tangdown:주제\n- 이 문서는 `p` 의 `a` 이다\n\n"+ // 1-3
		"## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n- `adm` 은 `../adm` 에서 참조한다\n\n"+ // 4-7
		"## tangdown:규칙\n- `r` 은 {v: 맥락[\"late\"]} 을 기준으로 하는 `f`.`R` 쓰는 규칙이다\n\n"+ // 8-10
		"## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n\n"+ // 11-14
		"## tangdown:업무\n- `e` 를 한다면\n"+ // 15-16
		"  1. `client` 는 필수다\n"+ // 17
		"  2. {a: 맥락[\"x\"], b: {c: 맥락[\"client\"]}} 로 `f`.`G` 한다\n"+ // 18
		"  3. `C` 이면 `f`.`G` 한다\n"+ // 19
		"  4. `adm`.`D` 이면 `f`.`G` 한다\n"+ // 20
		"  5. `C` 가 아니면 `f`.`H` 해서 {o: 맥락[\"x\"], p: 맥락[\"late\"]} 에 쓴다\n"+ // 21
		"  6. {a: 맥락[\"host\"], b: 맥락[\"nobody\"], c: 맥락[\"late\"]} 로 `f`.`G` 한다\n") // 22
	order := func(l diag.List) diag.List {
		var out diag.List
		for _, d := range l {
			if d.Code == diag.CodeContextReadOrder {
				out = append(out, d)
			}
		}
		return out
	}
	got := order(DiagnosePackageWith(p, PackageOptions{}))
	want := []struct{ line, col int }{{18, 10}, {19, 6}, {20, 6}}
	if len(got) != len(want) {
		t.Fatalf("host unknown: %v", got)
	}
	for i, w := range want {
		if got[i].Pos.Line != w.line || got[i].Pos.Col != w.col {
			t.Errorf("diag %d at %d:%d, want %d:%d (%s)", i, got[i].Pos.Line, got[i].Pos.Col, w.line, w.col, got[i].Message)
		}
	}
	if same := order(DiagnosePackage(p)); len(same) != len(got) {
		t.Errorf("DiagnosePackage is the zero options: %v", same)
	}
	got = order(DiagnosePackageWith(p, PackageOptions{HostKeys: []string{"host"}}))
	if len(got) != 4 || got[3].Pos.Line != 22 || got[3].Message != `step 6 of "e" reads context key "nobody" (a do argument) but no earlier step writes or requires it and the host does not provide it` {
		t.Fatalf("host keys: %v", got)
	}
}
