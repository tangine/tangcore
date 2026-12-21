//ff:func feature=check type=util control=selection
//ff:what localeOfKeyword — map a section keyword to en/ko, or error when it is in neither set
package check

import "fmt"

// localeOfKeyword maps a `## tangdown:` section keyword to its authoring locale:
// the seven EN keywords give "en", the seven KO keywords give "ko", and any
// other keyword is an error (encode cannot pick a codec without a locale).
func localeOfKeyword(keyword string) (string, error) {
	switch keyword {
	case "Subject", "See", "Definitions", "Rules", "Cases", "Provides", "Internal":
		return "en", nil
	case "주제", "참조", "정의", "규칙", "사안", "업무", "내부":
		return "ko", nil
	default:
		return "", fmt.Errorf("cannot determine locale: unknown section keyword %q in first `## tangdown:` header", keyword)
	}
}
