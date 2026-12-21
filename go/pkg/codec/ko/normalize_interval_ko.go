//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what normalizeIntervalKo — convert a KO interval token (초/분/시간 or clock) to its canonical form
package ko

import "strings"

// normalizeIntervalKo converts a KO interval token (마다 already stripped) to the
// English canonical form the AST and .geul stream store: <digits>초→s, 분→m,
// 시간→h (so "30초"→"30s", "5분"→"5m", "1시간"→"1h"). A clock time such as "7:00"
// or an already-canonical ASCII interval (canonicalIntervalKo) passes through
// verbatim. ok is false for anything else — an empty token, a unit without a
// number, or an unknown unit such as "30 바나나".
func normalizeIntervalKo(raw string) (string, bool) {
	units := []struct{ ko, en string }{{"시간", "h"}, {"초", "s"}, {"분", "m"}}
	for _, u := range units {
		num, ok := strings.CutSuffix(raw, u.ko)
		num = strings.TrimSpace(num)
		if ok && isDigitsKo(num) {
			return num + u.en, true
		}
	}
	return raw, canonicalIntervalKo(raw)
}
