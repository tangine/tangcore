//ff:func feature=custom type=rule control=sequence
//ff:what codeLevel — 진단 코드의 종류 글자(P·V·L)가 요구하는 수준. TS[PVL]-NNN 꼴이 아니면 false
package custom

// codeLevel returns the level the kind letter of code demands: P and V
// are LevelCheck, L is LevelLint. ok is false when code is not
// TS<P|V|L>-<three digits>.
func codeLevel(code string) (level Level, ok bool) {
	m := codePattern.FindStringSubmatch(code)
	if m == nil {
		return "", false
	}
	if m[1] == "L" {
		return LevelLint, true
	}
	return LevelCheck, true
}
