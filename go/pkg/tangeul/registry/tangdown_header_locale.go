//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what tangdownHeaderLocale — whether a markdown text is a TANGDOWN document, and in which locale: ko for a Korean section header, else en
package registry

import (
	"strings"
	"unicode"
)

// tangdownHeaderLocale reports the locale of the markdown text src as a TANGDOWN
// document, which its first `## tangdown:` section header outside fenced code
// blocks (``` or ~~~) fixes (TANGEUL.ko.md §파일 형식 — one locale per
// document; a later header of the other locale is TGP-002): "ko" when that
// header names its section in Korean (any non-ASCII letter, as
// `## tangdown:주제`), "en" otherwise, and "" when there is no header — the text
// is then not a TANGDOWN document.
func tangdownHeaderLocale(src []byte) string {
	fenced := false
	for _, line := range strings.Split(string(src), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
			continue
		}
		name, isHeader := strings.CutPrefix(strings.TrimRight(line, "\r"), "## tangdown:")
		if fenced || !isHeader {
			continue
		}
		if strings.IndexFunc(name, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
			return "ko"
		}
		return "en"
	}
	return ""
}
