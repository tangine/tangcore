//ff:func feature=check type=test-helper control=sequence
//ff:what stubbedDir — test helper: a fresh temporary directory that is a workspace of docStubs, where the example documents pass the Funcs check
package check

import "testing"

// stubbedDir returns a fresh temporary directory made a workspace of
// docStubs (writeFuncsStubs): an example document written there passes the
// Funcs check, its host packages located.
func stubbedDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFuncsStubs(t, dir, docStubs)
	return dir
}
