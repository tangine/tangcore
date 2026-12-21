//ff:func feature=custom type=util control=sequence
//ff:what qualifiers.set — import 하나가 tangine이면 그 이름을 둔다
package custom

// set keeps name when import path p is the tangine package; other
// imports do not matter here.
func (q *qualifiers) set(p, name string) {
	if p == tanginePath {
		q.tangine = name
	}
}
