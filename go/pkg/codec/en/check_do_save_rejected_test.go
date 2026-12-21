//ff:func feature=tangdown type=util control=sequence
//ff:what checkDoSaveRejected — assert Save of a document with provides do statements failed with the explicit error
package en

import (
	"strings"
	"testing"
)

// checkDoSaveRejected fails the test unless err, the result of saving the
// fixture p, is the stream's explicit error for a provides do statement (GEUL
// TOULMIN has no slot for it).
func checkDoSaveRejected(t *testing.T, p string, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "a do statement cannot be encoded") {
		t.Errorf("%s: Save of a provides do statement: err = %v, want the explicit cannot-be-encoded error", p, err)
	}
}
