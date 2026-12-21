//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestLocaleCodes — the KO and EN forms of each faulty document draw the same diagnostic codes from `tangdown check md`
package ko

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/en"
)

// TestLocaleCodes writes each fault once per locale — removed forms (the old
// subject, condition rules, run/check/undo and the old output in a body, a
// do in a case), structure (no judging/executing section, an empty Cases
// section, a `- ` item in a numbered body, a repeated section), placement
// and range errors, and reference errors — and checks that both locales
// draw the same set of codes, as `tangdown check md` reports them — non-empty but
// for the two modifier placements both locales accept.
func TestLocaleCodes(t *testing.T) {
	const koHead = "## tangdown:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tangdown:참조\n- `f` 는 `app/f` 에서 참조한다\n\n"
	const enHead = "## tangdown:Subject\n- this document is `d` of `p`\n\n## tangdown:See\n- see `f` from `app/f`\n\n"
	const koRules = "## tangdown:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n- `s` 는 `f`.`S` 쓰는 규칙이다\n\n"
	const enRules = "## tangdown:Rules\n- `r` uses `f`.`R`\n- `s` uses `f`.`S`\n\n"
	const koCase = "## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	const enCase = "## tangdown:Cases\n- in case of `C`\n  1. `r` is a general rule\n"
	const koEp = "\n## tangdown:업무\n- `e` 를 한다면\n"
	const enEp = "\n## tangdown:Provides\n- provides `e`\n"
	pairs := []struct{ name, ko, en string }{
		{"old subject", "## tangdown:주제\n- 이 문서는 `d` 이다\n\n" + koRules + koCase, "## tangdown:Subject\n- this document is `d`\n\n" + enRules + enCase},
		{"no section", koHead + koRules, enHead + enRules},
		{"empty cases", koHead + koRules + "## tangdown:사안\n", enHead + enRules + "## tangdown:Cases\n"},
		{"condition rule", koHead + "## tangdown:규칙\n- `x` 가 비어 있으면 `n` 이다\n\n" + koCase, enHead + "## tangdown:Rules\n- `n` when `x` is empty\n\n" + enCase},
		{"multi-line condition rule", koHead + "## tangdown:규칙\n- 다음이면 `n` 이다\n  - `x` 가 비어 있으면\n\n" + koCase, enHead + "## tangdown:Rules\n- `n` when\n  - `x` is empty\n\n" + enCase},
		{"qualified rule name", koHead + "## tangdown:규칙\n- `f`.`n` 은 `f`.`R` 쓰는 규칙이다\n\n" + koCase, enHead + "## tangdown:Rules\n- `f`.`n` uses `f`.`R`\n\n" + enCase},
		{"run in body", koHead + koRules + koCase + koEp + "  1. `C` 면 `C` 진행한다\n", enHead + enRules + enCase + enEp + "  1. run `C` when `C`\n"},
		{"check in body", koHead + koRules + koCase + koEp + "  1. `C` 판정한다\n", enHead + enRules + enCase + enEp + "  1. check `C`\n"},
		{"undo in body", koHead + koRules + koCase + koEp + "  1. `C` 면 `f`.`U` 로 되돌린다\n", enHead + enRules + enCase + enEp + "  1. undo `f`.`U` when `C`\n"},
		{"old output", koHead + koRules + koCase + koEp + "  1. `f`.`G` 해서 맥락[\"k\"] 에 v 를 쓴다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` into ctx[\"k\"] as v\n"},
		{"do in case", koHead + koRules + koCase + "  2. `r` 면 `f`.`G` 한다\n", enHead + enRules + enCase + "  2. do `f`.`G` when `r`\n"},
		{"dash in case body", koHead + koRules + "## tangdown:사안\n- `C` 의 경우에\n  - `r` 은 일반 규칙이다\n", enHead + enRules + "## tangdown:Cases\n- in case of `C`\n  - `r` is a general rule\n"},
		{"dash in endpoint body", koHead + koRules + koCase + koEp + "  - `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  - do `f`.`G`\n"},
		{"numbering gap", koHead + koRules + koCase + koEp + "  1. `f`.`G` 한다\n  3. `f`.`H` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G`\n  3. do `f`.`H`\n"},
		{"repeated section", koHead + koRules + koRules + koCase, enHead + enRules + enRules + enCase},
		{"weight out of range", koHead + koRules + "## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 가중치 1.5 의 일반 규칙이다\n", enHead + enRules + "## tangdown:Cases\n- in case of `C`\n  1. `r` is a general rule qualified 1.5\n"},
		{"force out of range", koHead + koRules + koCase + "  2. `s` 는 반박 규칙이다\n  3. `s` 면 `r` 을 1.5의 세기로 공격한다\n", enHead + enRules + enCase + "  2. `s` is a counter rule\n  3. `s` attacks `r` with force 1.5\n"},
		{"short supersede chain", koHead + koRules + koCase + "  2. `s` 는 일반 규칙이다\n  3. `r` > `s` 순서로 배제한다\n", enHead + enRules + enCase + "  2. `s` is a general rule\n  3. supersede in order: `r` > `s`\n"},
		{"unknown do condition", koHead + koRules + koCase + koEp + "  1. `없음` 면 `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` when `없음`\n"},
		{"undeclared do condition alias", koHead + koRules + koCase + koEp + "  1. `g`.`C` 면 `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` when `g`.`C`\n"},
		{"unless with gate", koHead + koRules + koCase + koEp + "  1. `C` 가 아니면 확신 75% 이상이면 `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` unless `C` if at least 75% certain\n"},
		{"required in internal", koHead + koRules + koCase + "\n## tangdown:내부\n- start 발생 시\n  1. `x` 는 필수다\n", enHead + enRules + enCase + "\n## tangdown:Internal\n- on start\n  1. `x` is required\n"},
		{"bad every unit", koHead + koRules + koCase + "\n## tangdown:내부\n- 매 3일마다\n  1. 한 번만 `f`.`G` 한다\n", enHead + enRules + enCase + "\n## tangdown:Internal\n- every 3 days\n  1. do `f`.`G` once\n"},
		{"unreadable duration", koHead + koRules + koCase + "\n## tangdown:내부\n- 매 3d마다\n  1. 한 번만 `f`.`G` 한다\n", enHead + enRules + enCase + "\n## tangdown:Internal\n- every 3d\n  1. do `f`.`G` once\n"},
		{"internal do without once", koHead + koRules + koCase + "\n## tangdown:내부\n- start 발생 시\n  1. `f`.`G` 한다\n", enHead + enRules + enCase + "\n## tangdown:Internal\n- on start\n  1. do `f`.`G`\n"},
		{"args on checking node", koHead + koRules + koCase + "- `D` 의 경우에\n  1. `k` 는 {a: 1} 을 기준으로 하는 `C` 판정 쓰는 일반 규칙이다\n", enHead + enRules + enCase + "- in case of `D`\n  1. `k` is a general rule checking `C` with {a: 1}\n"},
		{"terms on checking node", koHead + "## tangdown:정의\n- `t` 는 1 을 뜻한다\n\n" + koRules + koCase + "- `D` 의 경우에\n  1. `k` 는 `t` 을 기준으로 하는 `C` 판정 쓰는 일반 규칙이다\n", enHead + "## tangdown:Definitions\n- `t` means 1\n\n" + enRules + enCase + "- in case of `D`\n  1. `k` is a general rule checking `C` with `t`\n"},
		{"grounds on checking node", koHead + koRules + koCase + "- `D` 의 경우에\n  1. `k` 는 `b` 를 근거로 하는 `C` 판정 쓰는 일반 규칙이다\n", enHead + enRules + enCase + "- in case of `D`\n  1. `k` is a general rule checking `C` grounded on `b`\n"},
		{"terms on bound rule", koHead + "## tangdown:정의\n- `t` 는 1 을 뜻한다\n\n" + koRules + "## tangdown:사안\n- `C` 의 경우에\n  1. `r` 은 `t` 을 기준으로 하는 일반 규칙이다\n", enHead + "## tangdown:Definitions\n- `t` means 1\n\n" + enRules + "## tangdown:Cases\n- in case of `C`\n  1. `r` is a general rule with `t`\n"},
		{"gate out of range", koHead + koRules + koCase + koEp + "  1. `C` 확신 40% 이상이면 `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` when `C` if at least 40% certain\n"},
		{"undeclared function alias", koHead + koRules + koCase + koEp + "  1. `g`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `g`.`G`\n"},
		{"foreign ctx spelling", koHead + koRules + koCase + koEp + "  1. {a: ctx[\"x\"]} 로 `f`.`G` 한다\n", enHead + enRules + enCase + enEp + "  1. do `f`.`G` with {a: 맥락[\"x\"]}\n"},
		{"duplicate case", koHead + koRules + koCase + koCase[len("## tangdown:사안\n"):], enHead + enRules + enCase + enCase[len("## tangdown:Cases\n"):]},
	}
	// A checking node takes definition terms and grounds without a
	// diagnostic in either locale (only `{…}` is TGV-022).
	clean := map[string]bool{"terms on checking node": true, "grounds on checking node": true}
	var diffs []string
	for _, p := range pairs {
		k := localeCodes(KoCodec{}, p.ko, "x.md")
		e := localeCodes(en.ENCodec{}, p.en, "x.md")
		if (len(k) == 0) != clean[p.name] || !reflect.DeepEqual(k, e) {
			diffs = append(diffs, p.name+": ko "+strings.Join(k, ",")+" / en "+strings.Join(e, ","))
		}
	}
	if len(diffs) > 0 {
		t.Fatalf("locale code mismatches:\n%s", strings.Join(diffs, "\n"))
	}
}
