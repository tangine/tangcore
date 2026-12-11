//ff:type feature=cli type=model
//ff:what kh, eh, kr, er, kc, ec, ke, ee — the KO/EN document fragments TestLocalePairs builds its pairs from
package tangocli

// The fragments the rows of TestLocalePairs build their documents from, each
// KO with its EN counterpart: the subject and See sections (kh, eh; the alias
// f of app/f), a rules section (kr, er; the rule r of f.R), a cases section
// (kc, ec; case C with the general node r) and the head of an endpoints
// section (ke, ee; endpoint e, its body left to the row).
const (
	kh = "## tango:주제\n- 이 문서는 `p` 의 `d` 이다\n\n## tango:참조\n- `f` 는 `app/f` 에서 참조한다\n\n"
	eh = "## tango:Subject\n- this document is `d` of `p`\n\n## tango:See\n- see `f` from `app/f`\n\n"
	kr = "## tango:규칙\n- `r` 은 `f`.`R` 쓰는 규칙이다\n\n"
	er = "## tango:Rules\n- `r` uses `f`.`R`\n\n"
	kc = "## tango:사안\n- `C` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	ec = "## tango:Cases\n- in case of `C`\n  1. `r` is a general rule\n"
	ke = "\n## tango:업무\n- `e` 를 한다면\n"
	ee = "\n## tango:Provides\n- provides `e`\n"
)
