//ff:type feature=custom type=model
//ff:what topFunc — 패키지 함수 선언 하나(이름·시그니처 꼴로 가른 종류·종류가 없는 까닭·위치)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// topFunc is one package-level function declaration (methods are not
// recorded). kind is KindRule or KindDo by signature, "" otherwise, with
// reason saying why (hostShape). pos is the function name.
type topFunc struct {
	name   string
	kind   Kind
	reason string
	pos    diagnostic.Pos
}
