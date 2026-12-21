//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what entriesFromLines — reduce raw section lines to list-item entries, reporting every unreadable line
package parser

import (
	"strings"
	"unicode"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// entriesFromLines drops blank lines and records each list-item line's indent
// width, trimmed text, 1-based file line number and the byte column of the
// trimmed text. Any other non-blank line
// is unreadable input inside a tangdown section and is reported at its line.
func entriesFromLines(lines []string, lineOffset int, path string) ([]lineEntry, []error) {
	var entries []lineEntry
	var errs []error
	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, _, _, ok := parseItemLine(trimmed); !ok {
			errs = append(errs, errAt(path, lineOffset+i, diag.CodeUnreadableLine, "unreadable line in tangdown section: %s: %q", nonItemLineReason(trimmed), trimmed))
			continue
		}
		col := len(raw) - len(strings.TrimLeftFunc(raw, unicode.IsSpace)) + 1
		entries = append(entries, lineEntry{Indent: lineIndent(raw), Text: trimmed, Line: lineOffset + i, Col: col})
	}
	return entries, errs
}
