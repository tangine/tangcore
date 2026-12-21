//ff:type feature=custom type=model
//ff:what Kind — Funcs 항목 함수의 종류(rule, do). 시그니처 꼴로 정한다
package custom

// Kind is the kind of a registered function, from its signature
// (tangine.KindOf, tangdown gen). do and undo have the same signature; TANGDOWN
// has no undo any more, so a do is KindDo whatever its TANGDOWN place.
type Kind string

// Function kinds by signature.
const (
	KindRule Kind = "rule" // func(tangine.Context, tangine.Backing) (float64, any); (bool, any) is deprecated, removed at the next cleanup
	KindDo   Kind = "do"   // func(tangine.Context, tangine.Backing) error
)
