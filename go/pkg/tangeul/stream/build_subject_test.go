//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildSubject — the two Subject labels become Subject and Package; any other count is an error
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestBuildSubject reads a document and a package label in order and rejects a
// Namespace node with only one label (the removed single-name subject).
func TestBuildSubject(t *testing.T) {
	d := newDec(testWire)
	ref, err := buildSubject(d, 1, map[tangine.TID][]string{1: {"GetUser", "admin"}})
	if err != nil || ref.Sec != tangine.SectionSubject || d.ast.Subject != "GetUser" || d.ast.Package != "admin" {
		t.Fatalf("got %q of %q ref=%+v err=%v", d.ast.Subject, d.ast.Package, ref, err)
	}
	if _, err := buildSubject(newDec(testWire), 1, map[tangine.TID][]string{1: {"GetUser"}}); err == nil {
		t.Fatal("one label: want error")
	}
}
