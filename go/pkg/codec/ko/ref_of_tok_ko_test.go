//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRefOfTokKo — one name is a local reference, two an aliased one
package ko

import (
	"testing"
)

func TestRefOfTokKo(t *testing.T) {
	if r := refOfTokKo(tokKo{Kind: tkNameKo, Parts: []string{"f"}}); r.Alias != "" || r.Name != "f" {
		t.Errorf("refOfTokKo(`f`) = %+v, want local f", r)
	}
	if r := refOfTokKo(tokKo{Kind: tkNameKo, Parts: []string{"a", "f"}}); r.Alias != "a" || r.Name != "f" {
		t.Errorf("refOfTokKo(`a`.`f`) = %+v, want a.f", r)
	}
}
