//ff:func feature=custom type=util control=sequence
//ff:what qualifiers.set — import 하나가 toulmin이면 그 이름을 둔다
package custom

// set keeps name when import path p is the toulmin package; other
// imports do not matter here.
func (q *qualifiers) set(p, name string) {
	if p == toulminPath {
		q.toulmin = name
	}
}
