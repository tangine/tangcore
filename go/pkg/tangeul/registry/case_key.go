//ff:func feature=tangdown type=util control=sequence
//ff:what caseKey — the checking-graph key of a case: its document's absolute path and its name
package registry

import "path/filepath"

// caseKey returns the checking-graph key of case name of document d of
// package p: d's absolute path, "#", the case name. Keying by the absolute
// path keeps a document reached through two relative routes one vertex.
func caseKey(p *tangdownPackage, d *packageDoc, name string) string {
	return filepath.Join(p.Abs, filepath.Base(d.Path)) + "#" + name
}
