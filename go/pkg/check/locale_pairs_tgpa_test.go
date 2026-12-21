//ff:func feature=check type=test control=sequence
//ff:what localePairsTGPa — the KO/EN document pairs of TGP-001…012 for TestLocalePairs
package check

// localePairsTGPa returns the KO/EN document pairs of the codes TGP-001…012 (see
// localePair): one row per sub-case, each pair the same fault written in
// either edition, with the code both must give and where.
func localePairsTGPa() []localePair {
	return []localePair{
		{code: "TGP-001", sub: "001 header ###", want: "TGP-001", ko: kh + kr + "#" + kc, en: eh + er + "#" + ec, koAt: "10:1", enAt: "10:1"},
		{code: "TGP-001", sub: "001 header ##tangdown", want: "TGP-001", ko: kh + kr + "##tangdown:사안\n", en: eh + er + "##tangdown:Cases\n", koAt: "10:1", enAt: "10:1"},
		{code: "TGP-001", sub: "001 empty name", want: "TGP-001", ko: kh + kr + "## tangdown:\n" + kc, en: eh + er + "## tangdown:\n" + ec, koAt: "10:1", enAt: "10:1"},
		{code: "TGP-002", sub: "002 unknown", want: "TGP-002", ko: kh + kr + kc + "\n## tangdown:기타\n", en: eh + er + ec + "\n## tangdown:Other\n", koAt: "14:1", enAt: "14:1"},
		{code: "TGP-002", sub: "002 other locale", want: "TGP-002", ko: kh + kr + kc + "\n## tangdown:Provides\n", en: eh + er + ec + "\n## tangdown:업무\n", koAt: "14:1", enAt: "14:1"},
		{code: "TGP-003", sub: "003 dup", want: "TGP-003", ko: kh + kr + kr + kc, en: eh + er + er + ec, koAt: "10:1", enAt: "10:1"},
		{code: "TGP-004", sub: "004 order", want: "TGP-004", ko: kh + kc + "\n" + kr, en: eh + ec + "\n" + er, koAt: "11:1", enAt: "11:1"},
		{code: "TGP-005", sub: "005 no subject", want: "TGP-005", ko: kr + kc, en: er + ec, koAt: "1:1", enAt: "1:1"},
		{code: "TGP-005", sub: "005 no judge", want: "TGP-005", ko: kh + kr, en: eh + er, koAt: "1:1", enAt: "1:1"},
		{code: "TGP-005", sub: "005 subject two items", want: "TGP-005", ko: "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n- 이 문서는 `p` 의 `e` 이다\n\n" + kr + kc, en: "## tangdown:Subject\n- this document is `d` of `p`\n- this document is `e` of `p`\n\n" + er + ec, koAt: "3:3", enAt: "3:3"},
		{code: "TGP-005", sub: "005 empty cases", want: "TGP-005", ko: kh + kr + "## tangdown:사안\n", en: eh + er + "## tangdown:Cases\n", koAt: "10:1", enAt: "10:1"},
		{code: "TGP-005", sub: "005 empty subject", want: "TGP-005", ko: "## tangdown:주제\n\n" + kr + kc, en: "## tangdown:Subject\n\n" + er + ec, koAt: "1:1", enAt: "1:1"},
		{code: "TGP-006", sub: "006 prose", want: "TGP-006", ko: kh + kr + kc + "prose here\n", en: eh + er + ec + "prose here\n", koAt: "13:1", enAt: "13:1"},
		{code: "TGP-006", sub: "006 star", want: "TGP-006", ko: kh + kr + kc + "* x\n", en: eh + er + ec + "* x\n", koAt: "13:1", enAt: "13:1"},
		{code: "TGP-006", sub: "006 fence", want: "TGP-006", ko: kh + kr + kc + "```\nx\n```\n", en: eh + er + ec + "```\nx\n```\n", koAt: "13:1", enAt: "13:1"},
		{code: "TGP-007", sub: "007 indent", want: "TGP-010", ko: kh + "## tangdown:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n - `s` 는 `f`.`S` 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses `f`.`R`\n - `s` uses `f`.`S`\n\n" + ec, koAt: "9:4", enAt: "9:4"},
		{code: "TGP-007", sub: "007 nested indent", want: "TGV-002", ko: kh + kr + kc + "  2. `r` 은 일반 규칙이다\n", en: eh + er + ec + "  2. `r` is a general rule\n", koAt: "13:6", enAt: "13:6"},
		{code: "TGP-007", sub: "007 nested indent2", want: "TGP-008", ko: kh + kr + kc + "   2. `s` 는 일반 규칙이다\n", en: eh + er + ec + "   2. `s` is a general rule\n", koAt: "13:7", enAt: "13:7"},
		{code: "TGP-008", sub: "008 gap", want: "TGP-008", ko: kh + kr + kc + "  3. `r` 은 반박 규칙이다\n", en: eh + er + ec + "  3. `r` is a counter rule\n", koAt: "13:6", enAt: "13:6"},
		{code: "TGP-008", sub: "008 start2", want: "TGP-008", ko: kh + kr + "## tangdown:사안\n- `C` 의 경우에\n  2. `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of `C`\n  2. `r` is a general rule\n", koAt: "12:6", enAt: "12:6"},
		{code: "TGP-009", sub: "009 dash case", want: "TGP-009", ko: kh + kr + "## tangdown:사안\n- `C` 의 경우에\n  - `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of `C`\n  - `r` is a general rule\n", koAt: "12:5", enAt: "12:5"},
		{code: "TGP-009", sub: "009 dash ep", want: "TGP-009", ko: kh + kr + kc + ke + "  - `f`.`G` 한다\n", en: eh + er + ec + ee + "  - do `f`.`G`\n", koAt: "16:5", enAt: "16:5"},
		{code: "TGP-009", sub: "009 dash internal", want: "TGP-009", ko: kh + kr + kc + "\n## tangdown:내부\n- start 발생 시\n  - 한 번만 `f`.`G` 한다\n", en: eh + er + ec + "\n## tangdown:Internal\n- on start\n  - do `f`.`G` once\n", koAt: "16:5", enAt: "16:5"},
		{code: "TGP-010", sub: "010 nested under rule", want: "TGP-010", ko: kh + "## tangdown:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n  - `s` 는 `f`.`S` 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses `f`.`R`\n  - `s` uses `f`.`S`\n\n" + ec, koAt: "9:5", enAt: "9:5"},
		{code: "TGP-010", sub: "010 nested under node", want: "TGP-010", ko: kh + kr + kc + "    1. `r` 은 일반 규칙이다\n", en: eh + er + ec + "    1. `r` is a general rule\n", koAt: "13:8", enAt: "13:8"},
		{code: "TGP-010", sub: "010 under list def", want: "TGP-010", ko: kh + "## tangdown:정의\n- `x` 는 [\"a\"] 을 뜻한다\n  - `y` 를 가진다, 타입 Text\n\n" + kr + kc, en: eh + "## tangdown:Definitions\n- `x` means [\"a\"]\n  - has `y` as Text\n\n" + er + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-010", sub: "010 under file def", want: "TGP-010", ko: kh + "## tangdown:정의\n- `x` 는 `JSON list` 을 \"./x.json\" 파일에서 읽는다\n  - `y` 를 가진다, 타입 Text\n\n" + kr + kc, en: eh + "## tangdown:Definitions\n- `x` reads `JSON list` from \"./x.json\"\n  - has `y` as Text\n\n" + er + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-010", sub: "010 under const def", want: "TGP-010", ko: kh + "## tangdown:정의\n- `x` 는 1 을 뜻한다\n  - `y` 를 가진다, 타입 Text\n\n" + kr + kc, en: eh + "## tangdown:Definitions\n- `x` means 1\n  - has `y` as Text\n\n" + er + ec, koAt: "9:5", enAt: "9:5"},
		{code: "TGP-010", sub: "010 under subject", want: "TGP-010", ko: "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n  - 이 문서는 `p` 의 `d` 이다\n\n" + kr + kc, en: "## tangdown:Subject\n- this document is `d` of `p`\n  - this document is `d` of `p`\n\n" + er + ec, koAt: "3:5", enAt: "3:5"},
		{code: "TGP-011", sub: "011 ep empty", want: "TGP-011", ko: kh + kr + kc + ke, en: eh + er + ec + ee, koAt: "15:3", enAt: "15:3"},
		{code: "TGP-011", sub: "011 internal empty", want: "TGP-011", ko: kh + kr + kc + "\n## tangdown:내부\n- start 발생 시\n", en: eh + er + ec + "\n## tangdown:Internal\n- on start\n", koAt: "15:3", enAt: "15:3"},
		{code: "TGP-011", sub: "011 struct empty", want: "TGP-011", ko: kh + "## tangdown:정의\n- `x` 는 다음을 뜻한다\n\n" + kr + kc, en: eh + "## tangdown:Definitions\n- `x` means\n\n" + er + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-011", sub: "011 struck only", want: "TGP-011", ko: kh + kr + kc + ke + "  1. ~~`f`.`G` 한다~~\n", en: eh + er + ec + ee + "  1. ~~do `f`.`G`~~\n", koAt: "15:3", enAt: "15:3"},
		{code: "TGP-011", sub: "011 case empty", want: "TGV-027", ko: kh + kr + "## tangdown:사안\n- `C` 의 경우에\n", en: eh + er + "## tangdown:Cases\n- in case of `C`\n", koAt: "11:3", enAt: "11:3"},
		{code: "TGP-007", sub: "007 shallower", want: "TGP-007", ko: kh + kr + "## tangdown:사안\n- `C` 의 경우에\n    1. `r` 은 일반 규칙이다\n  2. `s` 는 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of `C`\n    1. `r` is a general rule\n  2. `s` is a general rule\n", koAt: "13:6", enAt: "13:6"},
		{code: "TGP-012", sub: "012 empty name", want: "TGP-012", ko: kh + kr + "## tangdown:사안\n- `` 의 경우에\n  1. `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of ``\n  1. `r` is a general rule\n", koAt: "11:3", enAt: "11:3"},
		{code: "TGP-012", sub: "012 lead space", want: "TGP-012", ko: kh + kr + "## tangdown:사안\n- ` C` 의 경우에\n  1. `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of ` C`\n  1. `r` is a general rule\n", koAt: "11:3", enAt: "11:3"},
		{code: "TGP-012", sub: "012 double space", want: "TGP-012", ko: kh + kr + "## tangdown:사안\n- `a  b` 의 경우에\n  1. `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of `a  b`\n  1. `r` is a general rule\n", koAt: "11:3", enAt: "11:3"},
		{code: "TGP-012", sub: "012 ctrl", want: "TGP-012", ko: kh + kr + "## tangdown:사안\n- `a\tb` 의 경우에\n  1. `r` 은 일반 규칙이다\n", en: eh + er + "## tangdown:Cases\n- in case of `a\tb`\n  1. `r` is a general rule\n", koAt: "11:3", enAt: "11:3"},
		{code: "TGP-012", sub: "012 in rule ref", want: "TGP-012", ko: kh + "## tangdown:규칙\n- `r` 은 `f`.` R` 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses `f`.` R`\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-012", sub: "unclosed backtick name", want: "TGP-012", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `s 면 `r` 무효다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. don't `r when `s`\n", koAt: "14:6", enAt: "14:6"},
	}
}
