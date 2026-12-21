//ff:func feature=tangdown type=codegen control=sequence dimension=1
//ff:what TestQuoteGraphName — tests quoteGraphName formats the judgment key
package gen

import "testing"

func TestQuoteGraphName(t *testing.T) {
	got := quoteGraphName("caseA")
	want := `"caseA"`
	if got != want {
		t.Errorf("quoteGraphName() = %q, want %q", got, want)
	}
}
