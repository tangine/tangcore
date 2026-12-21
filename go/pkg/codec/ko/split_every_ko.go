//ff:func feature=tangdown type=parser control=sequence
//ff:what splitEveryKo — split the text after 매 into the raw interval and the remainder
package ko

import "strings"

// splitEveryKo splits the text after 매 into the raw interval and whatever
// follows it. The interval ends at its 마다 (`30초마다`), which the remainder does
// not include, so a until clause is found with or without the separating comma
// (`30초마다 `C` 까지`). A 마다-less clock time (`7:00`) ends at the first comma
// or blank.
func splitEveryKo(s string) (raw, rest string) {
	s = strings.TrimSpace(s)
	if i := indexOutsideQuotesKo(s, "마다"); i >= 0 {
		return strings.TrimSpace(s[:i]), s[i+len("마다"):]
	}
	if j := strings.IndexAny(s, ", \t"); j >= 0 {
		return s[:j], s[j:]
	}
	return s, ""
}
