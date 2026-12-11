//ff:func feature=cli type=model control=sequence
//ff:what TestCliLoaderRegistryLookupDefinitionLoader — lookup finds a registered loader and misses an unknown type
package tangocli

import "testing"

func TestCliLoaderRegistryLookupDefinitionLoader(t *testing.T) {
	r := cliLoaderRegistry{"JSON list": jsonListLoader{}}
	if l, ok := r.LookupDefinitionLoader("JSON list"); !ok || l == nil {
		t.Error("JSON list: want registered loader")
	}
	if _, ok := r.LookupDefinitionLoader("CSV"); ok {
		t.Error("CSV: want not registered")
	}
}
