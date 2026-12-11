//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestLocaleOfKeyword — localeOfKeyword maps EN/KO section keywords and rejects others
package tangocli

import "testing"

func TestLocaleOfKeyword(t *testing.T) {
	cases := map[string]string{"Subject": "en", "Internal": "en", "주제": "ko", "내부": "ko", "Bogus": ""}
	for kw, want := range cases {
		got, err := localeOfKeyword(kw)
		if got != want || (want == "") != (err != nil) {
			t.Errorf("localeOfKeyword(%q) = %q, %v; want %q", kw, got, err, want)
		}
	}
}
