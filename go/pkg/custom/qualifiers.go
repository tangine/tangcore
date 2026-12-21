//ff:type feature=custom type=model
//ff:what qualifiers — 한 파일에서 tangine 패키지를 가리키는 이름(별칭 포함)
package custom

// qualifiers holds the name one file uses for the tangine package (""
// when not imported; "." or "_" for a dot or blank import, which never
// qualifies a type).
type qualifiers struct {
	tangine string
}
