//ff:func feature=tangdown type=util control=sequence
//ff:what TestApplyLateNames — queued names are filled once declared; an undeclared Edge Id errors
package stream

import "testing"

// TestApplyLateNames fills a queued reference and rejects one no node declared.
func TestApplyLateNames(t *testing.T) {
	d := newDec(testWire)
	var got string
	deferName(d, 5, "exec", func(n string) { got = n })
	d.nodeName[5] = "late"
	if err := applyLateNames(d); err != nil || got != "late" {
		t.Fatalf("declared: got %q, %v", got, err)
	}
	deferName(d, 6, "exec", func(n string) { got = n })
	if err := applyLateNames(d); err == nil {
		t.Fatal("undeclared: want error")
	}
}
