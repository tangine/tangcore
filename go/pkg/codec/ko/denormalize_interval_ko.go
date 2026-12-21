//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what denormalizeIntervalKo — convert a canonical interval token back to its KO 초/분/시간 form
package ko

import "strings"

// denormalizeIntervalKo converts an English canonical interval token (as stored in
// the AST / .geul stream) back to its KO 매 ~마다 form: <digits>s→초, m→분, h→시간
// (so "30s"→"30초", "5m"→"5분", "1h"→"1시간"). Any other token — a clock time such
// as "7:00" or a compound/word interval such as "1h30m" or "1hour" — passes
// through verbatim, which normalizeIntervalKo accepts back unchanged. It is the
// inverse of normalizeIntervalKo.
func denormalizeIntervalKo(iv string) string {
	units := []struct{ en, ko string }{{"h", "시간"}, {"s", "초"}, {"m", "분"}}
	for _, u := range units {
		if num, ok := strings.CutSuffix(iv, u.en); ok && isDigitsKo(num) {
			return num + u.ko
		}
	}
	return iv
}
