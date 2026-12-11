//ff:func feature=custom type=rule control=sequence
//ff:what checkCode — 진단 코드 형식(TS[PVL]-NNN)과 글자↔수준 일치를 검사(yongol diagnostic.CheckCode의 TS 부분)
package custom

import "fmt"

// checkCode reports an error when code is not TS<P|V|L>-<three digits>,
// or when its kind letter disagrees with level: P and V go with
// LevelCheck, L with LevelLint. The tests run it over every code.
func checkCode(code string, level Level) error {
	want, ok := codeLevel(code)
	if !ok {
		return fmt.Errorf("diagnostic code %q is not TS<P|V|L>-<three digits>", code)
	}
	if want != level {
		return fmt.Errorf("diagnostic code %q needs level %s, got %q", code, want, level)
	}
	return nil
}
