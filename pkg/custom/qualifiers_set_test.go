//ff:func feature=custom type=test control=sequence
//ff:what qualifiers.set — toulmin 경로만 이름을 두고 다른 경로는 무시한다
package custom

import "testing"

func TestQualifiersSet(t *testing.T) {
	var q qualifiers
	q.set(toulminPath, "tm")
	q.set("context", "stdctx")
	q.set("fmt", "fmt")
	if q != (qualifiers{toulmin: "tm"}) {
		t.Errorf("q = %+v", q)
	}
}
