//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFilePathMissKo — a file definition whole but for its path (none, unquoted, two) is a path miss; any other miss is not
package ko

import "testing"

func TestFilePathMissKo(t *testing.T) {
	cases := map[string]bool{
		"`x` 는 `L` 을 ./x.json 파일에서 읽는다":    true,
		"`x` 는 `L` 을 \"a\" \"b\" 파일에서 읽는다": true,
		"`x` `L` 파일에서 읽는다":                 true,
		"`x` 는 `L` 을 \"a\" 파일에서 읽는다":       false,
		"`x` 는 \"a\" 파일에서 읽는다":             false,
		"x 는 `L` 을 \"a\" 파일에서 읽는다":         false,
		"`x` 는 `L` 을 \"a\" 에서 읽는다":         false,
		"`x` 읽는다":                          false,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := filePathMissKo(toks); got != want {
			t.Errorf("filePathMissKo(%q) = %v, want %v", in, got, want)
		}
	}
}
