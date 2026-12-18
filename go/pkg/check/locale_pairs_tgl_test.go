//ff:func feature=check type=test control=sequence
//ff:what localePairsTGL — the KO/EN document pairs of TGL-001…006 for TestLocalePairs
package check

// localePairsTGL returns the KO/EN document pairs of the codes TGL-001…006 (see
// localePair): one row per sub-case, each pair the same fault written in
// either edition, with the code both must give and where.
func localePairsTGL() []localePair {
	return []localePair{
		{code: "TGL-006", sub: "L006 fixed edge", want: "TGL-006", ko: kh + kr + kc + "  2. `s` 는 일반 규칙이다\n  3. `s` 면 `r` 를 100% 지지한다\n     - 틱을 반복할수록 20% 강화한다.\n     - 최대 100%까지\n", en: eh + er + ec + "  2. `s` is a general rule\n  3. `s` supports `r` with force 1\n     - Strengthen by 20% per tick.\n     - Maximum 100%.\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGL-001", sub: "L001 internal no once", want: "TGL-001", ko: kh + kr + kc + "\n## tango:내부\n- start 발생 시\n  1. `f`.`G` 한다\n", en: eh + er + ec + "\n## tango:Internal\n- on start\n  1. do `f`.`G`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGL-002", sub: "L002 gate blocks", want: "TGL-002", ko: kh + kr + kc + ke + "  1. `C` 확신 40% 이하면 `f`.`G` 한다\n", en: eh + er + ec + ee + "  1. do `f`.`G` when `C` if at most 40% certain\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGL-003", sub: "L003 gate passes", want: "TGL-003", ko: kh + kr + kc + ke + "  1. `C` 확신 40% 이상이면 `f`.`G` 한다\n", en: eh + er + ec + ee + "  1. do `f`.`G` when `C` if at least 40% certain\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGL-004", sub: "L004 clock", want: "TGL-004", ko: kh + kr + kc + "\n## tango:내부\n- 매 7:00\n  1. 한 번만 `f`.`G` 한다\n", en: eh + er + ec + "\n## tango:Internal\n- every 7:00\n  1. do `f`.`G` once\n", koAt: "15:3", enAt: "15:3"},
		{code: "TGL-004", sub: "L004 clock2", want: "TGL-004", ko: kh + kr + kc + "\n## tango:내부\n- 매 7:00마다\n  1. 한 번만 `f`.`G` 한다\n", en: eh + er + ec + "\n## tango:Internal\n- every 7:00\n  1. do `f`.`G` once\n", koAt: "15:3", enAt: "15:3"},
		{code: "TGL-005", sub: "L005 pkg dir", want: "TGL-005", koTree: map[string]string{"q/a.md": "## tango:주제\n- 이 문서는 `p` 의 `a` 이다\n\n## tango:참조\n- `f` 는 `app/f` 에서 참조한다\n\n" + kr + "## tango:사안\n- `x` 의 경우에\n  1. `r` 은 일반 규칙이다\n"}, enTree: map[string]string{"q/a.md": "## tango:Subject\n- this document is `a` of `p`\n\n## tango:See\n- see `f` from `app/f`\n\n" + er + "## tango:Cases\n- in case of `x`\n  1. `r` is a general rule\n"}, koAt: "q/a.md:2:17", enAt: "q/a.md:2:27"},
	}
}
