//ff:func feature=tangdown type=util control=sequence
//ff:what goFilePath — the path of a document's generated Go file: the document path with its extension replaced by .go
package translatego

import (
	"path/filepath"
	"strings"
)

// goFilePath names the Go file generated from the document at docPath: the
// same directory and base name, the extension (.md) replaced by .go — so
// `shop/order.md` gives `shop/order.go`. validate.goFileName mirrors it for
// the reserved-file-name check (TGV-038).
func goFilePath(docPath string) string {
	return strings.TrimSuffix(docPath, filepath.Ext(docPath)) + ".go"
}
