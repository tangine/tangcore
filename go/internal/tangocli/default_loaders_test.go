//ff:func feature=cli type=command control=sequence
//ff:what TestDefaultLoaders — the CLI registry ships exactly the `JSON list` loader
package tangocli

import "testing"

func TestDefaultLoaders(t *testing.T) {
	r := defaultLoaders()
	if _, ok := r["JSON list"].(jsonListLoader); !ok || len(r) != 1 {
		t.Errorf("defaultLoaders() = %#v, want only the JSON list loader", r)
	}
}
