//ff:func feature=cli type=command control=sequence
//ff:what checkFile — the single-document check of one .md or .geul file: its parse diagnostics, else validate + lint, and its Funcs errors
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/diag"

// checkFile checks the document file at path as a package of one document
// (checkDocument) and returns its diagnostics alone.
func checkFile(path string) (diag.List, error) {
	_, diags, err := checkDocument(path)
	return diags, err
}
