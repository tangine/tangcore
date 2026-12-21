//ff:func feature=tangdown type=util control=sequence
//ff:what goFileName — the name of the Go file generated from a document file (mirror of translatego's goFilePath)
package validate

import (
	"path/filepath"
	"strings"
)

// goFileName returns the base name of the Go file generated from the
// document at path, the way translatego names it (goFilePath): the document file's
// own base name with its extension (.md, .geul) replaced by .go — `주문.md`
// gives `주문.go`. No transliteration is applied: the file name, unlike Go
// identifiers, keeps Hangul.
func goFileName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base)) + ".go"
}
