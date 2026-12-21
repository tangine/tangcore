//ff:func feature=tangdown type=codegen control=sequence dimension=1
//ff:what TestOnceKey — tests onceKey formats the composite once-guard key
package gen

import "testing"

func TestOnceKey(t *testing.T) {
	got := onceKey("orders", "place order", 3)
	want := "once:orders.place order#3"
	if got != want {
		t.Errorf("onceKey() = %q, want %q", got, want)
	}
}
