//ff:func feature=tango type=util control=sequence
//ff:what TestReservedEntries — each identifier wrapped with a labelled owner at line 0
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestReservedEntries(t *testing.T) {
	want := []goIdentEntry{{"g", `generated name "g"`, ast.Span{Line: 0}}}
	if got := reservedEntries("generated name", []string{"g"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
