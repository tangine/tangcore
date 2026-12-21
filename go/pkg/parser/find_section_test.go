//ff:func feature=tangdown type=parser control=sequence
//ff:what TestFindSection — finds a present section and reports a missing one
package parser

import "testing"

func TestFindSection(t *testing.T) {
	secs := []section{{Name: "Subject", HeaderLine: 1}, {Name: "Cases", HeaderLine: 4}}
	if sec, ok := findSection(secs, "Cases"); !ok || sec.HeaderLine != 4 {
		t.Fatalf("expected Cases at line 4, got %+v %v", sec, ok)
	}
	if _, ok := findSection(secs, "Rules"); ok {
		t.Fatal("expected Rules to be missing")
	}
}
