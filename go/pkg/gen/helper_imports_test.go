//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestHelperImports — each helper flag gates exactly the imports its helper code uses
package gen

import (
	"reflect"
	"testing"
)

func TestHelperImports(t *testing.T) {
	const tm = "github.com/tangine/tangine/go/pkg/tangine"
	cases := []struct {
		f    genFlags
		want []string
	}{
		{genFlags{}, nil},
		{genFlags{NeedsTangdown: true, NeedsTime: true}, nil},
		{genFlags{NeedsCaseHelper: true}, []string{tm}},
	}
	for _, c := range cases {
		var got []string
		for _, s := range helperImports(c.f) {
			got = append(got, s.Path)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("helperImports(%+v) = %v, want %v", c.f, got, c.want)
		}
	}
}
