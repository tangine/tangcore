//ff:func feature=check type=test control=sequence
//ff:what localePairsTGPd — the KO/EN document pairs of TGP-020…026 for TestLocalePairs
package check

// localePairsTGPd returns the KO/EN document pairs of the codes TGP-020…026 (see
// localePair): one row per sub-case, each pair the same fault written in
// either edition, with the code both must give and where.
func localePairsTGPd() []localePair {
	return []localePair{
		{code: "TGP-020", sub: "020 do in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` 면 `f`.`G` 한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. do `f`.`G` when `r`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 uncond do in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `f`.`G` 한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. do `f`.`G`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 once in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. 한 번만 `f`.`G` 한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. do `f`.`G` once\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 output do in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `f`.`G` 해서 {a: 맥락[\"k\"]} 에 쓴다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. do `f`.`G` into {a: ctx[\"k\"]}\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 run in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` 면 `C` 진행한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. run `C` when `r`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 undo in case", want: "TGP-020", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` 면 `f`.`U` 로 되돌린다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. undo `f`.`U` when `r`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-020", sub: "020 run in body", want: "TGP-020", ko: kh + kr + kc + ke + "  1. `C` 면 `C` 진행한다\n", en: eh + er + ec + ee + "  1. run `C` when `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 check in body", want: "TGP-020", ko: kh + kr + kc + ke + "  1. `C` 판정한다\n", en: eh + er + ec + ee + "  1. check `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 undo in body", want: "TGP-020", ko: kh + kr + kc + ke + "  1. `C` 면 `f`.`U` 로 되돌린다\n", en: eh + er + ec + ee + "  1. undo `f`.`U` when `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 run in internal", want: "TGP-020", ko: kh + kr + kc + "\n## tangdown:내부\n- start 발생 시\n  1. `C` 면 `C` 진행한다\n", en: eh + er + ec + "\n## tangdown:Internal\n- on start\n  1. run `C` when `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 check in internal", want: "TGP-020", ko: kh + kr + kc + "\n## tangdown:내부\n- start 발생 시\n  1. `C` 판정한다\n", en: eh + er + ec + "\n## tangdown:Internal\n- on start\n  1. check `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 undo in internal", want: "TGP-020", ko: kh + kr + kc + "\n## tangdown:내부\n- start 발생 시\n  1. `C` 면 `f`.`U` 로 되돌린다\n", en: eh + er + ec + "\n## tangdown:Internal\n- on start\n  1. undo `f`.`U` when `C`\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 old output", want: "TGP-020", ko: kh + kr + kc + ke + "  1. `f`.`G` 해서 맥락[\"k\"] 에 v 를 쓴다\n", en: eh + er + ec + ee + "  1. do `f`.`G` into ctx[\"k\"] as v\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-020", sub: "020 old subject", want: "TGP-020", ko: "## tangdown:주제\n- 이 문서는 `d` 이다\n\n" + kr + kc, en: "## tangdown:Subject\n- this document is `d`\n\n" + er + ec, koAt: "2:3", enAt: "2:3"},
		{code: "TGP-020", sub: "020 cond rule", want: "TGP-020", ko: kh + "## tangdown:규칙\n- `x` 가 비어 있으면 `n` 이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `n` when `x` is empty\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-020", sub: "020 multi cond rule", want: "TGP-020", ko: kh + "## tangdown:규칙\n- 다음이면 `n` 이다\n  - `x` 가 비어 있으면\n\n" + kc, en: eh + "## tangdown:Rules\n- `n` when\n  - `x` is empty\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-021", sub: "021 unless gate", want: "TGP-021", ko: kh + kr + kc + ke + "  1. `C` 가 아니면 확신 75% 이상이면 `f`.`G` 한다\n", en: eh + er + ec + ee + "  1. do `f`.`G` unless `C` if at least 75% certain\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-021", sub: "021 gate no cond", want: "TGP-014", ko: kh + kr + kc + ke + "  1. 확신 75% 이상이면 `f`.`G` 한다\n", en: eh + er + ec + ee + "  1. do `f`.`G` if at least 75% certain\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-021", sub: "021 unless no cond", want: "TGP-014", ko: kh + kr + kc + ke + "  1. 아니면 `f`.`G` 한다\n", en: eh + er + ec + ee + "  1. do `f`.`G` unless\n", koAt: "16:6", enAt: "16:6"},
		{code: "TGP-022", sub: "022 short chain", want: "TGP-022", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` > `s` 순서로 배제한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. supersede in order: `r` > `s`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-022", sub: "022 repeat chain", want: "TGP-022", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` > `s` > `r` 순서로 배제한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. supersede in order: `r` > `s` > `r`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-022", sub: "022 repeat chain2", want: "TGP-022", ko: kh + kr + kc + "  2. `s` 는 반박 규칙이다\n  3. `r` > `s` > `s` 순서로 배제한다\n", en: eh + er + ec + "  2. `s` is a counter rule\n  3. supersede in order: `r` > `s` > `s`\n", koAt: "14:6", enAt: "14:6"},
		{code: "TGP-024", sub: "024 weight on rule", want: "TGP-024", ko: kh + "## tangdown:규칙\n- `r` 은 가중치 0.5 의 `f`.`R` 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses `f`.`R` qualified 0.5\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-024", sub: "024 level on rule", want: "TGP-024", ko: kh + "## tangdown:규칙\n- `r` 은 실패를 보고하는 `f`.`R` 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses `f`.`R`, level fail\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-024", sub: "024 checking on rule", want: "TGP-024", ko: kh + "## tangdown:규칙\n- `r` 은 `C` 판정 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` uses checking `C`\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-024", sub: "024 checking on rule2", want: "TGP-024", ko: kh + "## tangdown:규칙\n- `r` 은 `C` 판정 쓰는 규칙이다\n\n" + kc, en: eh + "## tangdown:Rules\n- `r` checking `C`\n\n" + ec, koAt: "8:3", enAt: "8:3"},
		{code: "TGP-026", sub: "026 see go import path", want: "TGP-026", ko: "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `f` 는 `github.com/tangine/tangstd/go/pkg/f` 에서 참조한다\n\n" + kr + kc, en: "## tangdown:Subject\n- this document is `d` of `p`\n\n## tangdown:See\n- see `f` from `github.com/tangine/tangstd/go/pkg/f`\n\n" + er + ec, koAt: "5:3", enAt: "5:3"},
	}
}
