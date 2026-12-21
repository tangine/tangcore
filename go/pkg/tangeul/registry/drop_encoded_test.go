//ff:func feature=tangdown type=util control=sequence
//ff:what TestDropEncoded — a .geul beside its .md source is dropped, a lone .geul and other names stay
package registry

import (
	"reflect"
	"testing"
)

func TestDropEncoded(t *testing.T) {
	got := dropEncoded([]string{"a.geul", "a.md", "b.geul", "c.txt"})
	if want := []string{"a.md", "b.geul", "c.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("dropEncoded = %v, want %v", got, want)
	}
}
