//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestSnapshotLists — materialized list Backing become plain name → values snapshots
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestSnapshotLists(t *testing.T) {
	got := snapshotLists(map[string]tangine.StringListSpec{
		"domains": tangine.NewStringListSpec("domains", []string{"a,b", "c"}),
		"empty":   tangine.NewStringListSpec("empty", nil),
	})
	if len(got) != 2 || !reflect.DeepEqual(got["domains"], []string{"a,b", "c"}) || len(got["empty"]) != 0 {
		t.Fatalf("snapshotLists = %#v", got)
	}
	if got := snapshotLists(nil); len(got) != 0 {
		t.Fatalf("nil input = %#v, want empty", got)
	}
}
