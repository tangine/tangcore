//ff:func feature=custom type=test control=iteration dimension=1
//ff:what underPath — 경로 자신과 "/" 아래 하위 경로만 맞고, 접두 글자만 같은 경로나 빈 목록은 아니다
package custom

import "testing"

func TestUnderPath(t *testing.T) {
	prefixes := []string{"net/http", "a/b"}
	for path, want := range map[string]bool{
		"net/http":       true,
		"net/http/pprof": true,
		"net/http2":      false,
		"net":            false,
		"a/b/c/d":        true,
		"a/bc":           false,
	} {
		if got := underPath(path, prefixes); got != want {
			t.Errorf("underPath(%q) = %v, want %v", path, got, want)
		}
	}
	if underPath("net/http", nil) {
		t.Error("empty prefixes matched")
	}
}
