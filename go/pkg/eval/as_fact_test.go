//ff:func feature=tangdown type=engine control=sequence
//ff:what asFact — asserts an evidence value is a tangine.Fact and returns it
package eval

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// asFact asserts that ev is a tangine.Fact and returns it, failing the test
// otherwise.
func asFact(t *testing.T, ev any) tangine.Fact {
	t.Helper()
	f, ok := ev.(tangine.Fact)
	if !ok {
		t.Fatalf("evidence is not a Fact: %T", ev)
	}
	return f
}
