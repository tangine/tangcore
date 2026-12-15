//ff:func feature=cli type=model control=iteration dimension=1
//ff:what TestJSONListLoaderLoadDefinition — the `JSON list` loader accepts one []string and rejects other content
package tangocli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/materialize"
)

func TestJSONListLoaderLoadDefinition(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, body string
		want       []string
		wantErr    bool
	}{
		{"list", `["a", "b", "a"]`, []string{"a", "b", "a"}, false},
		{"empty", ` [] `, []string{}, false},
		{"null", `null`, nil, true},
		{"numbers", `[1]`, nil, true},
		{"trailing", `["a"] x`, nil, true},
	}
	for _, c := range cases {
		p := filepath.Join(dir, c.name+".json")
		if err := os.WriteFile(p, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		snap, err := jsonListLoader{}.LoadDefinition(materialize.DefinitionLoadRequest{ResolvedPath: p})
		if (err != nil) != c.wantErr || (!c.wantErr && !reflect.DeepEqual(snap.Strings, c.want)) {
			t.Errorf("%s: got %#v, %v; want %#v (err %v)", c.name, snap.Strings, err, c.want, c.wantErr)
		}
	}
	if _, err := (jsonListLoader{}).LoadDefinition(materialize.DefinitionLoadRequest{ResolvedPath: filepath.Join(dir, "none.json")}); err == nil {
		t.Error("missing file: want error")
	}
}
