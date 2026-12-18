//ff:func feature=tango type=parser control=selection
//ff:what caseFormKo — select a 사안 body item's statement form by its sentence-final keyword
package ko

// caseFormKo selects the statement form of a 사안 body item from its
// sentence-final keyword: 규칙이다 (node registration), 무효다 (attack),
// 공격한다 (attack with force), 순서로 배제한다 (supersede chain), 배제한다
// (supersede), 필수다 (require — a ', 타입 T' tail may follow it), or an
// execution keyword (execFinalKo — not allowed in a case). "" is no form.
func caseFormKo(toks []tokKo) string {
	last := lastWordKo(toks)
	switch {
	case last == "규칙이다":
		return "node"
	case last == "반박한다" || last == "무효다" || last == "지지한다":
		return "attack"
	case last == "공격한다":
		return "force"
	case last == "배제한다" && hasWordKo(toks, "순서로"):
		return "chain"
	case last == "배제한다":
		return "supersede"
	case hasWordKo(toks, "필수다"):
		return "require"
	case execFinalKo[last] != "":
		return "exec"
	default:
		return ""
	}
}
