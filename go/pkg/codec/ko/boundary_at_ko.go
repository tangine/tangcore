//ff:func feature=tangdown type=parser control=selection
//ff:what boundaryAtKo — the problem of a do statement's block boundary marker at one token (로/으로, 해서, 에), or ""
package ko

// boundaryAtKo checks the do statement's token toks[i] against the boundary
// markers around its {…} blocks (§조사 정책 — they cannot be omitted): an
// output block follows 해서 and is followed by 에 (쓴다); any other block is
// an argument block followed by 로/으로; 해서 is followed by a block and
// 로/으로 follows one. It returns what is wrong there, or "".
func boundaryAtKo(toks []tokKo, i int) string {
	prev, next, cur := wordAtKo(toks, i-1), wordAtKo(toks, i+1), wordAtKo(toks, i)
	isBlock := func(j int) bool { return j >= 0 && j < len(toks) && toks[j].Kind == tkBlockKo }
	switch {
	case isBlock(i) && prev == "해서" && next != "에" && next != "에쓴다":
		return "an output block {…} needs 에 쓴다 after it"
	case isBlock(i) && prev != "해서" && next != "로" && next != "으로":
		return "an argument block {…} needs 로/으로 after it (an output block needs 해서 before it)"
	case cur == "해서" && !isBlock(i+1):
		return "expected an output block {…} after 해서"
	case (cur == "로" || cur == "으로") && !isBlock(i-1):
		return "expected an argument block {…} before " + cur
	default:
		return ""
	}
}
