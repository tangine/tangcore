//ff:func feature=custom type=util control=iteration dimension=1
//ff:what underPath — import 경로가 경로 목록의 어느 하나이거나 그 하위 경로인지
package custom

import "strings"

// underPath reports whether path is one of prefixes or below one of them
// (prefix + "/..."); "net/http2" is not below "net/http".
func underPath(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}
